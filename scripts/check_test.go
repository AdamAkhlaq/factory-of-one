// Acceptance tests for issue #1, criteria 4 and 5: `make check` and the script
// behind it, scripts/check.
//
// Each test builds a small throwaway git repository that holds a Go module,
// copies the real Makefile and scripts/check into it, and runs the check
// there. Nothing touches this repository, the network or the clock.
//
// This directory has no ordinary Go files, only tests. Go allows that:
// `go test ./...` runs them, and `go build ./...` skips the directory.
package scripts_test

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"
)

// The four steps of the check, in the order the issue gives. The tests use
// these names to say which steps a fixture breaks.
const (
	format = "format"
	vet    = "vet"
	tests  = "tests"
	build  = "build"
)

// thingTest is the fixture's own test. It leaves a marker file behind, so the
// outer test can tell whether the tests step really ran. The %d is filled in
// by fixture: 4 makes the test pass, anything else makes it fail. It calls
// t.Parallel() because TestTestsAreHermetic reads this file too.
const thingTest = `package thing

import (
	"os"
	"testing"
)

func TestDouble(t *testing.T) {
	t.Parallel()
	if err := os.WriteFile("TEST_RAN", nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if got := Double(2); got != %d {
		t.Fatalf("Double(2) = %%d", got)
	}
}
`

// fixture returns the files of a small Go module, as path -> content. With no
// arguments every step of the check passes on it. Each step named in broken
// gets one fault that only that step (or a later one) can catch.
func fixture(broken ...string) map[string]string {
	files := map[string]string{
		"go.mod":                       "module example.com/fixture\n\ngo 1.26\n",
		"README.md":                    "# Fixture\n",
		"docs/guide.md":                "A guide.\n",
		"cmd/facto/main.go":            "package main\n\nfunc main() {}\n",
		"internal/thing/thing.go":      "package thing\n\n// Double returns twice n.\nfunc Double(n int) int { return n * 2 }\n",
		"internal/thing/thing_test.go": fmt.Sprintf(thingTest, 4),
	}
	for _, step := range broken {
		switch step {
		case format:
			// Valid Go that gofmt would rewrite.
			files["internal/thing/unformatted.go"] = "package thing\n\nfunc   Unformatted( ) int {return 1}\n"
		case vet:
			// Compiles, and passes the few vet checks that `go test` runs by
			// itself. Only a full `go vet` reports the self-assignment.
			files["internal/thing/selfassign.go"] = "package thing\n\n// SelfAssign is wrong on purpose.\nfunc SelfAssign() int {\n\tn := 1\n\tn = n\n\treturn n\n}\n"
		case tests:
			files["internal/thing/thing_test.go"] = fmt.Sprintf(thingTest, 5)
		case build:
			// A main package with no func main passes vet and has no tests,
			// but cannot be built into a program.
			files["cmd/facto/main.go"] = "package main\n\n// Version stands in for real code.\nvar Version = \"dev\"\n"
		}
	}
	return files
}

// Text that proves a step ran, because only that step prints it.
const (
	vetMessage   = "self-assignment"
	buildMessage = "main is undeclared"
)

// skipSaid matches output that says the Go steps were skipped. The issue does
// not fix the wording, so any form of the word "skip" counts.
var skipSaid = regexp.MustCompile(`(?i)skip`)

// repo is a throwaway git repository for one test.
type repo struct {
	t    *testing.T
	dir  string
	env  []string
	base string // the commit that holds the fixture
}

// goCache asks the go command where its build cache is. sync.OnceValue runs
// the function once, however many parallel tests call goCache.
var goCache = sync.OnceValue(func() string {
	out, _ := exec.Command("go", "env", "GOCACHE").Output()
	return strings.TrimSpace(string(out))
})

// repoRoot walks up from the test's working directory to the directory that
// holds go.mod.
func repoRoot(t *testing.T) string {
	t.Helper() // failures are reported at the caller's line, not here
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("no go.mod found above the test directory")
		}
		dir = parent
	}
}

// newRepo creates a git repository with the given files, plus the real
// Makefile and scripts/check, all in one commit on main.
func newRepo(t *testing.T, files map[string]string) *repo {
	t.Helper()
	r := &repo{t: t, dir: t.TempDir()}
	// The check runs with this environment and nothing else. That keeps out
	// CI variables, the developer's git settings and any CHECK_BASE already
	// set. The build cache is shared so that the fixture compiles quickly.
	r.env = []string{
		"PATH=" + os.Getenv("PATH"),
		"HOME=" + t.TempDir(),
		"GOCACHE=" + goCache(),
		"GOPROXY=off", // any attempt to download fails at once
		"GIT_CONFIG_GLOBAL=" + os.DevNull,
		"GIT_CONFIG_SYSTEM=" + os.DevNull,
		"GIT_AUTHOR_NAME=Test",
		"GIT_AUTHOR_EMAIL=test@example.com",
		"GIT_COMMITTER_NAME=Test",
		"GIT_COMMITTER_EMAIL=test@example.com",
	}
	for path, content := range files {
		r.write(path, content)
	}
	for _, name := range []string{"Makefile", "scripts/check"} {
		src := filepath.Join(repoRoot(t), name)
		data, err := os.ReadFile(src)
		if err != nil {
			t.Fatal(err)
		}
		info, err := os.Stat(src)
		if err != nil {
			t.Fatal(err)
		}
		r.write(name, string(data))
		// Keep the file mode, so the script stays executable.
		if err := os.Chmod(filepath.Join(r.dir, name), info.Mode().Perm()); err != nil {
			t.Fatal(err)
		}
	}
	r.git("init", "--quiet", "--initial-branch=main")
	r.base = r.commit("base")
	return r
}

// write creates or replaces one file, given a path relative to the repo root.
func (r *repo) write(path, content string) {
	r.t.Helper()
	full := filepath.Join(r.dir, path)
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		r.t.Fatal(err)
	}
	if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
		r.t.Fatal(err)
	}
}

// run runs a command in the repo. It returns stdout and stderr together, and
// the exit code.
func (r *repo) run(extraEnv []string, name string, args ...string) (string, int) {
	r.t.Helper()
	cmd := exec.Command(name, args...)
	cmd.Dir = r.dir
	cmd.Env = append(cmd.Env, r.env...)
	cmd.Env = append(cmd.Env, extraEnv...)
	out, err := cmd.CombinedOutput()
	// A non-zero exit comes back as an *exec.ExitError. Any other error means
	// the command could not be started at all.
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		return string(out), exitErr.ExitCode()
	}
	if err != nil {
		r.t.Fatalf("could not run %s: %v", name, err)
	}
	return string(out), 0
}

// git runs a git command that must succeed, and returns its output.
func (r *repo) git(args ...string) string {
	r.t.Helper()
	out, code := r.run(nil, "git", args...)
	if code != 0 {
		r.t.Fatalf("git %v failed:\n%s", args, out)
	}
	return strings.TrimSpace(out)
}

// commit commits every change in the working tree and returns the commit ID.
func (r *repo) commit(message string) string {
	r.t.Helper()
	r.git("add", "--all")
	r.git("commit", "--quiet", "--message", message)
	return r.git("rev-parse", "HEAD")
}

// check runs scripts/check from the repo root, as `make check` does.
func (r *repo) check(extraEnv ...string) (string, int) {
	r.t.Helper()
	return r.run(extraEnv, filepath.Join(r.dir, "scripts", "check"))
}

// testsRan reports whether the fixture's own test ran and left its marker.
func (r *repo) testsRan() bool {
	_, err := os.Stat(filepath.Join(r.dir, "internal", "thing", "TEST_RAN"))
	return err == nil
}

// goTestLine matches lines that `go test` prints itself, such as
// "ok  example.com/fixture/internal/thing  0.002s". Those must not count as
// timings printed by the check.
var goTestLine = regexp.MustCompile(`^\s*(ok|\?|---|===)\s`)

// hasTiming reports whether some line of out both matches the pattern and
// holds a number. The issue does not fix the layout of the timings, so this
// only asks that each step's seconds share a line with the step's name.
func hasTiming(out, pattern string) bool {
	name := regexp.MustCompile(pattern)
	for _, line := range strings.Split(out, "\n") {
		if !goTestLine.MatchString(line) && name.MatchString(line) && strings.ContainsAny(line, "0123456789") {
			return true
		}
	}
	return false
}

// Criterion 4: on a healthy module the check passes, and prints the seconds
// each step took and the total.
//
// Criterion 5: this repository has one commit, no remote and no CHECK_BASE,
// so the changed files cannot be worked out. Every step must then run.
func TestCheckPassesAndPrintsTimings(t *testing.T) {
	t.Parallel()
	r := newRepo(t, fixture())

	out, code := r.check()
	if code != 0 {
		t.Fatalf("exit code = %d, want 0\n%s", code, out)
	}
	if !r.testsRan() {
		t.Errorf("the tests step did not run\n%s", out)
	}
	timings := []struct{ step, pattern string }{
		{"format", `(?i)\b(format|gofmt|fmt)\b`},
		{"vet", `(?i)\bvet\b`},
		{"tests", `(?i)\btests?\b`},
		{"build", `(?i)\bbuild\b`},
		{"total", `(?i)\btotal\b`},
	}
	for _, tc := range timings {
		if !hasTiming(out, tc.pattern) {
			t.Errorf("no line gives the seconds for %q\n%s", tc.step, out)
		}
	}
}

// Criterion 4: the steps run in the order format, vet, tests, build, and the
// check stops at the first failure with a non-zero exit code.
//
// Each fixture breaks several steps at once. Which later steps left a trace
// shows where the check stopped, and so the order it ran in.
func TestCheckStopsAtFirstFailure(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name   string
		broken []string
		// Which steps must have left a trace. Any other step must not have.
		wantVet, wantTests, wantBuild bool
	}{
		{"format fails and nothing after it runs", []string{format, vet, tests, build}, false, false, false},
		{"a format fault alone fails the check", []string{format}, false, false, false},
		{"vet fails, so tests and build do not run", []string{vet, tests, build}, true, false, false},
		{"tests fail, so build does not run", []string{tests, build}, false, true, false},
		{"build runs last and its failure fails the check", []string{build}, false, true, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			r := newRepo(t, fixture(tc.broken...))

			out, code := r.check()
			if code == 0 {
				t.Errorf("exit code = 0, want non-zero")
			}
			if got := strings.Contains(out, vetMessage); got != tc.wantVet {
				t.Errorf("vet reported its fault = %v, want %v", got, tc.wantVet)
			}
			if got := r.testsRan(); got != tc.wantTests {
				t.Errorf("tests ran = %v, want %v", got, tc.wantTests)
			}
			if got := strings.Contains(out, buildMessage); got != tc.wantBuild {
				t.Errorf("build reported its fault = %v, want %v", got, tc.wantBuild)
			}
			if t.Failed() {
				t.Logf("output of the check:\n%s", out)
			}
		})
	}
}

// Criterion 5: when every changed file is under docs/ or is a top-level .md
// file, the Go steps are skipped and the output says so. In every other case
// they run.
//
// The fixture has a format fault. So the check can only pass by skipping the
// Go steps, and it fails quickly when it does not skip them.
func TestCheckDocsOnlyFastPath(t *testing.T) {
	t.Parallel()

	// files is only a shorter name for the map type; the = makes it an alias.
	type files = map[string]string
	goEdit := files{"internal/thing/thing.go": "package thing\n\n// Double doubles n.\nfunc Double(n int) int { return n + n }\n"}
	docsEdit := files{"docs/guide.md": "A better guide.\n"}

	cases := []struct {
		name        string
		committed   files  // changes committed after the base commit
		uncommitted files  // changes left in the working tree
		base        string // CHECK_BASE; "" means the base commit
		wantSkip    bool
	}{
		{name: "a docs file, committed", committed: docsEdit, wantSkip: true},
		{name: "a top-level .md file, not yet committed", uncommitted: files{"README.md": "# Fixture, edited\n"}, wantSkip: true},
		{name: "any file type below docs/, and a new top-level .md", committed: files{"docs/img/diagram.svg": "<svg/>\n", "CHANGELOG.md": "# Changelog\n"}, wantSkip: true},

		{name: "a Go file, committed", committed: goEdit},
		{name: "docs committed, but a Go file edited in the working tree", committed: docsEdit, uncommitted: goEdit},
		{name: "a .md file below the top level", committed: files{"internal/thing/NOTES.md": "Notes.\n"}},
		{name: "a top-level file that is not .md", committed: files{"go.mod": "module example.com/fixture\n\ngo 1.26\n\n// edited\n"}},
		{name: "a directory whose name only starts with docs", committed: files{"docs2/guide.md": "A guide.\n"}},
		{name: "a docs directory below the top level", committed: files{"internal/docs/guide.txt": "A guide.\n"}},
		{name: "no changed files at all"},
		{name: "CHECK_BASE is not a commit, so the list cannot be worked out", committed: docsEdit, base: "no-such-commit"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			r := newRepo(t, fixture(format))
			for path, content := range tc.committed {
				r.write(path, content)
			}
			if len(tc.committed) > 0 {
				r.commit("change")
			}
			for path, content := range tc.uncommitted {
				r.write(path, content)
			}
			base := r.base
			if tc.base != "" {
				base = tc.base
			}

			out, code := r.check("CHECK_BASE=" + base)
			if !tc.wantSkip {
				if code == 0 {
					t.Errorf("exit code = 0, so the Go steps were skipped; want them to run and fail\n%s", out)
				}
				return
			}
			if code != 0 {
				t.Errorf("exit code = %d, want 0 with the Go steps skipped\n%s", code, out)
			}
			if !skipSaid.MatchString(out) {
				t.Errorf("the output does not say that the Go steps were skipped\n%s", out)
			}
			if r.testsRan() {
				t.Errorf("the tests step ran, want it skipped")
			}
		})
	}
}

// Criteria 4 and 5: `make check`, run from the repo root, is the same check.
// It passes on the script's exit code and lets CHECK_BASE through.
func TestMakeCheck(t *testing.T) {
	t.Parallel()

	t.Run("fails when a step fails", func(t *testing.T) {
		t.Parallel()
		r := newRepo(t, fixture(format))
		if out, code := r.run(nil, "make", "check"); code == 0 {
			t.Errorf("exit code = 0, want non-zero for an unformatted file\n%s", out)
		}
	})

	t.Run("takes the docs-only fast path", func(t *testing.T) {
		t.Parallel()
		r := newRepo(t, fixture(format))
		r.write("docs/guide.md", "A better guide.\n")
		out, code := r.run([]string{"CHECK_BASE=" + r.base}, "make", "check")
		if code != 0 || !skipSaid.MatchString(out) {
			t.Errorf("exit code = %d, want 0 and a note that the Go steps were skipped\n%s", code, out)
		}
	})
}
