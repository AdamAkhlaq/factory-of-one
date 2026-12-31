// Acceptance tests for issue #10, criteria 1 to 5 and 13: the rules about the
// files in the repo. The program that holds the rules is scripts/repocheck,
// and its interface is fixed by the amendment on the issue ("interfaces the
// tests can rely on"). The rules about the pull request are tested in
// repocheck_pr_test.go.
//
// These tests treat the program as a black box. They build it once, run it in
// small throwaway git repositories, and read its exit code and its output:
//
//   - exit code 0 when every rule passes, 1 when a rule fails, and 2 when the
//     program cannot run at all
//   - one line on standard output for each failure, in one of three forms:
//     "<rule>: <path>:<line>: <message>" for a rule about a line,
//     "<rule>: <path>: <message>" for a rule about a file, and
//     "<rule>: <message>" for a rule about the pull request
//   - one line for each rule that was skipped: "skipped: <rule>: <reason>"
//
// The wording of a message or a reason is not fixed, so no test reads it.
// Lines are counted from 1.
//
// Two of the rules look for a piece of text in every tracked file, and no
// file is exempt, so they judge this file too. That is why the constants
// todoWord and sessionText below are put together from parts.
package scripts_test

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"testing"
)

// The names of the rules, as the amendment fixes them.
const (
	ruleLinks       = "links"
	ruleTodo        = "todo"
	ruleBinary      = "binary"
	ruleTopLevel    = "top-level"
	ruleSessionLink = "session-link"
	ruleTitle       = "title"
	ruleBranch      = "branch"
	ruleIssueLink   = "issue-link"
)

var ruleNames = []string{
	ruleLinks, ruleTodo, ruleBinary, ruleTopLevel, ruleSessionLink,
	ruleTitle, ruleBranch, ruleIssueLink,
}

// The two pieces of text that the program looks for. Written in one piece,
// either would make this file break the rule it helps to test.
const (
	todoWord    = "TO" + "DO"
	sessionText = "claude.ai/code/" + "session_"
)

// rulesBuild holds the program once it is built. An anonymous struct is a
// handy way to keep a few related variables together.
var rulesBuild struct {
	once sync.Once
	dir  string // the directory that holds the program
	bin  string // the path of the program itself
	err  string // why the build failed, if it did
}

// rulesProgram builds scripts/repocheck and returns the path of the result.
// sync.Once makes the build happen one time, however many parallel tests ask
// for it. The others wait for the first to finish.
//
// The tests run this file and not `go run`, because `go run` exits with code
// 1 whatever code the program gave, and the tests have to tell 1 from 2.
func rulesProgram(t *testing.T) string {
	t.Helper()
	root := repoRoot(t)
	rulesBuild.once.Do(func() {
		dir, err := os.MkdirTemp("", "repocheck-")
		if err != nil {
			rulesBuild.err = err.Error()
			return
		}
		rulesBuild.dir = dir
		bin := filepath.Join(dir, "repocheck")
		cmd := exec.Command("go", "build", "-o", bin, "./scripts/repocheck")
		cmd.Dir = root
		// Use the Go that is installed, and never download anything.
		cmd.Env = append(os.Environ(), "GOTOOLCHAIN=local", "GOPROXY=off")
		if out, err := cmd.CombinedOutput(); err != nil {
			rulesBuild.err = fmt.Sprintf("%v\n%s", err, out)
			return
		}
		rulesBuild.bin = bin
	})
	if rulesBuild.err != "" {
		t.Fatalf("could not build scripts/repocheck: %s", rulesBuild.err)
	}
	return rulesBuild.bin
}

// TestMain is a special function. When a test package has one, `go test` calls
// it in place of running the tests directly, and m.Run() runs them. That
// gives one place for work that must happen after every test has finished:
// here, removing the program that rulesProgram built.
func TestMain(m *testing.M) {
	code := m.Run()
	if rulesBuild.dir != "" {
		os.RemoveAll(rulesBuild.dir)
	}
	os.Exit(code)
}

// newRulesRepo creates a git repository with a README.md and the given files,
// all in one commit on main. Unlike newRepo it copies nothing from this
// repository, so the rules judge only what the test put there.
func newRulesRepo(t *testing.T, files map[string]string) *repo {
	t.Helper()
	r := &repo{t: t, dir: t.TempDir()}
	// The program runs with this environment and nothing else. In CI the
	// tests themselves run with PR_TITLE and the other facts set. Leaving
	// them out here keeps them from leaking into a test.
	r.env = []string{
		"PATH=" + os.Getenv("PATH"),
		"HOME=" + t.TempDir(),
		"GIT_CONFIG_GLOBAL=" + os.DevNull,
		"GIT_CONFIG_SYSTEM=" + os.DevNull,
		"GIT_AUTHOR_NAME=Test",
		"GIT_AUTHOR_EMAIL=test@example.com",
		"GIT_COMMITTER_NAME=Test",
		"GIT_COMMITTER_EMAIL=test@example.com",
	}
	if _, ok := files["README.md"]; !ok {
		r.write("README.md", "# Fixture\n")
	}
	for path, content := range files {
		r.write(path, content)
	}
	r.git("init", "--quiet", "--initial-branch=main")
	r.base = r.commit("base")
	return r
}

// in returns the same repository for use inside a subtest. A test must
// report its failures through its own t, and r.t belongs to the test that
// made the repository. The copy shares the directory and holds the subtest's
// t. "c := *r" copies the struct that r points at.
func (r *repo) in(t *testing.T) *repo {
	c := *r
	c.t = t
	return &c
}

// rulesResult is what one run of the program gave back.
type rulesResult struct {
	stdout string
	stderr string
	code   int
}

// rules runs the program from the root of the repo, with extra environment
// variables if any are given.
func (r *repo) rules(extraEnv ...string) rulesResult {
	r.t.Helper()
	// slices.Clone copies the slice. Appending to the copy cannot change
	// r.env, which parallel subtests share.
	return runRules(r.t, r.dir, append(slices.Clone(r.env), extraEnv...))
}

// runRules runs the program in dir with exactly the environment env.
func runRules(t *testing.T, dir string, env []string) rulesResult {
	t.Helper()
	cmd := exec.Command(rulesProgram(t))
	cmd.Dir = dir
	cmd.Env = env
	// A bytes.Buffer collects what is written to it. Giving the command two
	// of them keeps standard output apart from standard error.
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()
	result := rulesResult{stdout: stdout.String(), stderr: stderr.String()}
	var exitErr *exec.ExitError
	switch {
	case errors.As(err, &exitErr):
		result.code = exitErr.ExitCode()
	case err != nil:
		t.Fatalf("could not run the program: %v", err)
	}
	return result
}

// String shows a result in a failure message. A type with a String method is
// printed through it by %s and %v.
func (res rulesResult) String() string {
	return fmt.Sprintf("exit code %d\n--- standard output ---\n%s--- standard error ---\n%s", res.code, res.stdout, res.stderr)
}

// failureLines returns the lines of standard output that report a failure:
// those that start with the name of a rule, a colon and a space.
func (res rulesResult) failureLines() []string {
	var lines []string
	for _, line := range strings.Split(res.stdout, "\n") {
		for _, rule := range ruleNames {
			if strings.HasPrefix(line, rule+": ") {
				lines = append(lines, line)
				break
			}
		}
	}
	return lines
}

// failure is one failure that a test expects.
type failure struct {
	rule string
	path string // "" for a rule about the pull request
	line int    // 0 for a rule about a whole file
	why  string // what the case is, for the message when it goes wrong
}

// pattern returns the regular expression that a line reporting f must match.
// \S at the end asks for a message that is not empty.
func (f failure) pattern() *regexp.Regexp {
	// QuoteMeta makes a path safe to use inside a pattern: the dot in
	// "guide.md" then matches a dot only.
	path := regexp.QuoteMeta(f.path)
	var where string
	switch {
	case f.path == "":
		where = ""
	case f.rule == ruleTopLevel:
		// The issue does not say whether a stray directory is reported under
		// its own name or under the file inside it. Both are accepted.
		where = path + `(/[^:\s]*)?: `
	case f.rule == ruleSessionLink:
		// The amendment does not say whether this rule is about a line or
		// about a file. Both forms are accepted, but a line must be right.
		where = path + fmt.Sprintf(`:(%d:)? `, f.line)
	case f.line > 0:
		where = path + fmt.Sprintf(`:%d: `, f.line)
	default:
		where = path + `: `
	}
	return regexp.MustCompile(`^` + regexp.QuoteMeta(f.rule) + `: ` + where + `\S`)
}

// String shows an expected failure in a message.
func (f failure) String() string {
	text := f.rule
	if f.path != "" {
		text += ": " + f.path
	}
	if f.line > 0 {
		text += fmt.Sprintf(":%d", f.line)
	}
	if f.why != "" {
		text += " (" + f.why + ")"
	}
	return text
}

// wantFailures fails the test unless the program reported exactly the given
// failures: every one of them, and nothing else. With no failures given, it
// asks for a clean pass. The three dots let a caller pass any number of
// failures, or a slice followed by three dots of its own.
func (res rulesResult) wantFailures(t *testing.T, want ...failure) {
	t.Helper()
	wantCode := 0
	if len(want) > 0 {
		wantCode = 1
	}
	if res.code != wantCode {
		t.Errorf("exit code = %d, want %d", res.code, wantCode)
	}

	lines := res.failureLines()
	used := make([]bool, len(lines)) // which lines an expected failure has claimed
	for _, f := range want {
		pattern := f.pattern()
		found := false
		for i, line := range lines {
			if !used[i] && pattern.MatchString(line) {
				used[i], found = true, true
				break
			}
		}
		if !found {
			t.Errorf("no line reports the failure %s; looked for a line matching %s", f, pattern)
		}
	}
	for i, line := range lines {
		if !used[i] {
			t.Errorf("unexpected failure reported: %q", line)
		}
	}
	if t.Failed() {
		t.Logf("the program gave: %s", res)
	}
}

// skipLine matches the line that says the rule was skipped, with a reason.
func skipLine(rule string) *regexp.Regexp {
	return regexp.MustCompile(`(?m)^skipped: ` + regexp.QuoteMeta(rule) + `: \S`)
}

// wantSkipped fails the test unless the output says each rule was skipped.
func (res rulesResult) wantSkipped(t *testing.T, rules ...string) {
	t.Helper()
	for _, rule := range rules {
		if !skipLine(rule).MatchString(res.stdout) {
			t.Errorf("no line \"skipped: %s: <reason>\" on standard output\n%s", rule, res)
		}
	}
}

// wantNotSkipped fails the test if the output says a rule was skipped.
func (res rulesResult) wantNotSkipped(t *testing.T, rules ...string) {
	t.Helper()
	for _, rule := range rules {
		if skipLine(rule).MatchString(res.stdout) {
			t.Errorf("the rule %s was skipped, want it applied\n%s", rule, res)
		}
	}
}

// page puts lines of text together into a file. A test that expects a
// failure on one of the lines marks it, and page works out the line number.
type page struct {
	path     string
	lines    []string
	failures []failure
}

// ok adds lines that must not be reported.
func (p *page) ok(lines ...string) {
	p.lines = append(p.lines, lines...)
}

// bad adds one line that the rule must report, and says why.
func (p *page) bad(rule, line, why string) {
	p.lines = append(p.lines, line)
	p.failures = append(p.failures, failure{rule: rule, path: p.path, line: len(p.lines), why: why})
}

// text returns the file's content.
func (p *page) text() string {
	return strings.Join(p.lines, "\n") + "\n"
}

// A healthy repository passes, and the program says nothing is wrong.
func TestRulesPassOnAHealthyRepo(t *testing.T) {
	t.Parallel()
	r := newRulesRepo(t, map[string]string{
		"README.md":               "# Fixture\n\nSee the [guide](docs/guide.md).\n",
		"docs/guide.md":           "# Guide\n\nBack to the [start](../README.md).\n",
		"internal/thing/thing.go": "package thing\n\n// Double returns twice n.\nfunc Double(n int) int { return n * 2 }\n",
	})
	r.rules().wantFailures(t)
}

// Criterion 1, the links rule: a Markdown link to a file in the repo that
// does not exist fails, with the file and the line. Links to websites, links
// inside code and bare anchors are not checked.
//
// The amendment adds the detail. A target is resolved from the directory of
// the file that holds the link, or from the repo root if it starts with "/".
// Anything from "#" or "?" on is dropped first, and anchors are not checked.
func TestRulesLinks(t *testing.T) {
	t.Parallel()

	fence := "```" // three backticks open and close a block of code in Markdown

	guide := &page{path: "docs/links.md"}
	guide.ok(
		"# Links",
		"",
		"[a file beside this one](guide.md)",
		"[up to the repo root](../README.md)",
		"[with an anchor](guide.md#usage)",
		"[with an anchor that is not there](guide.md#no-such-heading)",
		"[with a query](guide.md?plain=1)",
		"[from the repo root](/docs/guide.md)",
		"[a directory](img/)",
		"![an image](img/diagram.svg)",
		"[a website](https://example.com/missing.md)",
		"[a website over plain http](http://example.com/missing.md)",
		"[an address](mailto:someone@example.com)",
		"[this page](#links)",
		"Inline code is not a link: `[text](missing-inline.md)`.",
		fence+"md",
		"[inside a code block](missing-in-block.md)",
		fence,
	)
	guide.bad(ruleLinks, "[missing](missing.md)", "the file does not exist")
	guide.bad(ruleLinks, "![a missing image](img/missing.png)", "an image is checked like a link")
	guide.bad(ruleLinks, "[missing, with an anchor](missing.md#usage)", "the anchor is dropped and the file does not exist")
	guide.bad(ruleLinks, "[missing, with a query](missing.md?plain=1)", "the query is dropped and the file does not exist")
	guide.bad(ruleLinks, "[only at the repo root](README.md)", "README.md is at the root, not beside this file")
	guide.bad(ruleLinks, "[not at the repo root](/guide.md)", "guide.md is in docs, and a leading slash means the repo root")
	guide.bad(ruleLinks, "[up and then nothing](../missing.md)", "the file does not exist at the root")
	guide.bad(ruleLinks, "Text before [a link](missing.md) and text after.", "a link in the middle of a line")
	guide.ok(
		fence,
		"[inside a second code block](missing-in-block.md)",
		fence,
	)
	guide.bad(ruleLinks, "[after the second code block](missing-last.md)", "the code block above has closed")

	readme := &page{path: "README.md"}
	readme.ok(
		"# Fixture",
		"",
		"[the guide](docs/guide.md)",
	)
	readme.bad(ruleLinks, "[not beside this file](guide.md)", "guide.md is in docs, not at the root")

	r := newRulesRepo(t, map[string]string{
		guide.path:             guide.text(),
		readme.path:            readme.text(),
		"docs/guide.md":        "# Guide\n\n## Usage\n\nHow to use it.\n",
		"docs/img/diagram.svg": "<svg/>\n",
		// Only Markdown files are read for links.
		"docs/notes.txt": "[text](missing.md)\n",
	})
	// append joins the two lists of expected failures into one.
	r.rules().wantFailures(t, append(guide.failures, readme.failures...)...)
}

// Criterion 2, as the amendment narrows it: in a tracked text file that is
// not Markdown, a line with the to-do word and no "#<number>" fails.
// Markdown is prose and is not checked, so docs/kickoff.md needs no
// exemption of its own.
//
// The word is the one in capitals. The lower-case word is the name of the
// rule itself, and an ordinary word in code, so it must pass.
func TestRulesTodo(t *testing.T) {
	t.Parallel()

	code := &page{path: "internal/thing/thing.go"}
	code.ok("package thing", "")
	code.bad(ruleTodo, "// "+todoWord+": tidy this up", "no issue number")
	code.ok(
		"// "+todoWord+"(#12): tidy this up",
		"// "+todoWord+" #7: and this",
		"var todo = 1 // in lower case it is an ordinary word",
	)
	code.bad(ruleTodo, "// "+todoWord+": see issue 12", "a number without a # is not an issue number")
	code.bad(ruleTodo, "// "+todoWord+"(#abc): tidy this up", "a # without a number is not an issue number")
	code.bad(ruleTodo, "func F() {} // "+todoWord+" remove this", "the word comes after code")
	code.ok("// The line above has the word. This line has #12 and not the word.")

	script := &page{path: "scripts/tool"}
	script.ok("#!/bin/sh")
	script.bad(ruleTodo, "# "+todoWord+": make this faster", "a file with no extension is not Markdown")

	workflow := &page{path: ".github/workflows/extra.yml"}
	workflow.ok("name: extra")
	workflow.bad(ruleTodo, "# "+todoWord+" pin this action", "a YAML file is not Markdown")

	prose := todoWord + ": write this page.\n"
	r := newRulesRepo(t, map[string]string{
		code.path:     code.text(),
		script.path:   script.text(),
		workflow.path: workflow.text(),
		// Markdown files are not checked, wherever they are.
		"README.md":       "# Fixture\n\n" + prose,
		"docs/notes.md":   prose,
		"docs/kickoff.md": prose,
	})
	want := append(code.failures, script.failures...)
	want = append(want, workflow.failures...)
	r.rules().wantFailures(t, want...)
}

// Criterion 3, the binary rule: a tracked file that is not text fails. The
// amendment gives the test for "not text": a NUL byte, which is a byte with
// the value zero, among the first 8,000 bytes. Files with testdata as a path
// segment are exempt.
func TestRulesBinary(t *testing.T) {
	t.Parallel()
	const nul = "\x00"
	image := "\x89PNG\r\n\x1a\n" + nul + nul + nul + "\rIHDR" // how a PNG file starts

	r := newRulesRepo(t, map[string]string{
		"docs/img/logo.png": image,
		// The NUL is the 8,000th byte, the last one that is looked at.
		"docs/late.dat": strings.Repeat("a", 7999) + nul + "and more text\n",
		// The directory is not called testdata. Its name only ends that way.
		"docs/mytestdata/blob.bin": "blob" + nul,

		// The NUL is the 8,001st byte, the first one that is not looked at.
		"docs/later.dat": strings.Repeat("a", 8000) + nul + "and more text\n",
		// testdata is a path segment: at the top, in the middle, and deep.
		"testdata/blob.bin":                "blob" + nul,
		"internal/thing/testdata/blob.bin": "blob" + nul,
		"docs/testdata/img/logo.png":       image,
		// Text that is not plain ASCII, and a file with nothing in it.
		"docs/accents.txt": "Café, naïve, 日本語.\n",
		"docs/empty.txt":   "",
	})
	r.rules().wantFailures(t,
		failure{rule: ruleBinary, path: "docs/img/logo.png", why: "a NUL byte near the start"},
		failure{rule: ruleBinary, path: "docs/late.dat", why: "a NUL as the 8,000th byte"},
		failure{rule: ruleBinary, path: "docs/mytestdata/blob.bin", why: "mytestdata is not testdata"},
	)
}

// Criterion 4, the top-level rule: a tracked file or directory at the top of
// the repo fails unless its name is on the fixed list in the amendment.
func TestRulesTopLevel(t *testing.T) {
	t.Parallel()

	// One file at, or below, every name on the list.
	allowed := map[string]string{
		".claude/agents/builder.md":  "The builder.\n",
		".editorconfig":              "root = true\n",
		".github/dependabot.yml":     "version: 2\n",
		".gitignore":                 "*.out\n",
		"CHANGELOG.md":               "# Changelog\n",
		"CLAUDE.md":                  "# Fixture\n",
		"CODEOWNERS":                 "* @someone\n",
		"CONTRIBUTING.md":            "# Contributing\n",
		"LICENSE":                    "MIT License\n",
		"Makefile":                   "check:\n\t@true\n",
		"README.md":                  "# Fixture\n",
		"SECURITY.md":                "# Security\n",
		"cmd/facto/main.go":          "package main\n\nfunc main() {}\n",
		"docs/guide.md":              "# Guide\n",
		"go.mod":                     "module example.com/fixture\n\ngo 1.26\n",
		"go.sum":                     "",
		"internal/thing/thing.go":    "package thing\n",
		"scripts/check":              "#!/bin/sh\n",
		"templates/base/README.md":   "# Template\n",
		"testdata/sample/sample.txt": "A sample.\n",
		"facto.yaml":                 "version: 1\n",
	}

	t.Run("every name on the list is allowed", func(t *testing.T) {
		t.Parallel()
		newRulesRepo(t, allowed).rules().wantFailures(t)
	})

	t.Run("any other name fails", func(t *testing.T) {
		t.Parallel()
		// Each stray name holds one file, so each gives one failure.
		stray := map[string]string{
			"notes.txt":         "Some notes.\n",
			"Dockerfile":        "FROM scratch\n",
			".env.example":      "NAME=value\n",
			"extras/readme.txt": "Extras.\n",
			// A name that only starts with an allowed one.
			"docs2/guide.md": "# Guide\n",
			// Allowed below the top level, as every name is.
			"internal/notes.txt": "Some notes.\n",
		}
		r := newRulesRepo(t, stray)
		r.rules().wantFailures(t,
			failure{rule: ruleTopLevel, path: "notes.txt", why: "a file that is not on the list"},
			failure{rule: ruleTopLevel, path: "Dockerfile", why: "a file that is not on the list"},
			failure{rule: ruleTopLevel, path: ".env.example", why: "a hidden file that is not on the list"},
			failure{rule: ruleTopLevel, path: "extras", why: "a directory that is not on the list"},
			failure{rule: ruleTopLevel, path: "docs2", why: "docs2 is not docs"},
		)
	})
}

// Criterion 5, the session-link rule: a tracked text file that holds a Claude
// session URL fails. The amendment fixes the text that is looked for, and
// says that no file is exempt: not Markdown, not testdata, not the brief.
func TestRulesSessionLink(t *testing.T) {
	t.Parallel()
	url := "https://" + sessionText + "01ExampleOnly"

	r := newRulesRepo(t, map[string]string{
		"docs/notes/log.txt":               "Notes from the build.\n\nSession: " + url + "\n",
		"docs/guide.md":                    "# Guide\n\nBuilt in " + url + ".\n",
		"docs/kickoff.md":                  "# Brief\n\n" + url + "\n",
		"internal/thing/testdata/run.json": "{\n  \"session\": \"" + url + "\"\n}\n",
		"internal/thing/thing.go":          "package thing\n\n// Written in " + url + "\n",

		// None of these is a session URL.
		"docs/ok.md": "# Fine\n\nhttps://claude.ai/ and https://claude.com/claude-code are fine.\nSo is the word session_ by itself.\n",
	})
	r.rules().wantFailures(t,
		failure{rule: ruleSessionLink, path: "docs/notes/log.txt", line: 3, why: "a text file"},
		failure{rule: ruleSessionLink, path: "docs/guide.md", line: 3, why: "Markdown is not exempt"},
		failure{rule: ruleSessionLink, path: "docs/kickoff.md", line: 3, why: "the brief is not exempt"},
		failure{rule: ruleSessionLink, path: "internal/thing/testdata/run.json", line: 2, why: "testdata is not exempt"},
		failure{rule: ruleSessionLink, path: "internal/thing/thing.go", line: 3, why: "a Go file"},
	)
}

// The plan and the amendment: the program judges only the files that
// `git ls-files` lists. A file that git ignores, or does not track yet, is
// never judged, whatever is in it. Once it is added to git, it is.
func TestRulesJudgeOnlyTrackedFiles(t *testing.T) {
	t.Parallel()
	// One file that breaks every rule about files that it can.
	everything := "[missing](missing.md)\n// " + todoWord + ": tidy\nhttps://" + sessionText + "01ExampleOnly\n"

	r := newRulesRepo(t, map[string]string{
		".gitignore":    "*.log\n/build/\n",
		"docs/guide.md": "# Guide\n",
	})
	// Written after the commit, so git does not track any of these.
	r.write("stray.txt", everything)        // a stray top-level file
	r.write("docs/draft.md", everything)    // a broken link
	r.write("docs/blob.bin", "blob\x00")    // a binary
	r.write("debug.log", everything)        // ignored by name
	r.write("build/output.txt", everything) // in an ignored directory
	r.rules().wantFailures(t)

	// `git add` makes git track a file. It need not be committed.
	r.git("add", "docs/draft.md")
	r.rules().wantFailures(t,
		failure{rule: ruleLinks, path: "docs/draft.md", line: 1, why: "the file is tracked now"},
		failure{rule: ruleSessionLink, path: "docs/draft.md", line: 3, why: "the file is tracked now"},
	)
}

// The amendment: exit code 2 when the program itself cannot run, for example
// outside a git repo. That is a different answer from "a rule failed".
func TestRulesOutsideAGitRepo(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	res := runRules(t, dir, []string{
		"PATH=" + os.Getenv("PATH"),
		"HOME=" + t.TempDir(),
		"GIT_CONFIG_GLOBAL=" + os.DevNull,
		"GIT_CONFIG_SYSTEM=" + os.DevNull,
		// Stop git looking for a repository in the directories above this
		// one, in case the temporary directory is inside one.
		"GIT_CEILING_DIRECTORIES=" + filepath.Dir(dir),
	})
	if res.code != 2 {
		t.Errorf("exit code = %d outside a git repo, want 2\n%s", res.code, res)
	}
}

// Criterion 14, the part a test can prove: the files of this repository pass
// every rule about files. `make check` proves the same in its rules step.
// This test says so in the test output too, with the lines that fail.
//
// The rules about the pull request are left out. They depend on the branch
// that happens to be checked out and on the pull request, not on the files.
func TestRulesPassOnThisRepo(t *testing.T) {
	t.Parallel()
	// The program runs with the environment of the test, so that git finds
	// its settings as it does for `make check`, but without the facts about
	// a pull request that CI sets.
	var env []string
	for _, variable := range os.Environ() {
		if !strings.HasPrefix(variable, "PR_") {
			env = append(env, variable)
		}
	}
	res := runRules(t, repoRoot(t), env)
	if res.code == 2 {
		t.Fatalf("the program could not run on this repository\n%s", res)
	}
	for _, line := range res.failureLines() {
		rule, _, _ := strings.Cut(line, ": ")
		switch rule {
		case ruleLinks, ruleTodo, ruleBinary, ruleTopLevel, ruleSessionLink:
			t.Errorf("this repository breaks a rule: %s", line)
		}
	}
}
