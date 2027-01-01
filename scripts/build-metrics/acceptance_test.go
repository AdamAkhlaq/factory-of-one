// Acceptance tests for issue #38: scripts/build-metrics, the program that
// collects the build metrics and writes docs/metrics/data.jsonl and
// docs/metrics.md.
//
// The tests treat the program as a black box. They build it once and run it
// in a throwaway repository, with a fake `gh` in front of the real one (see
// fakegh_test.go) and a made-up GitHub behind it (see world_test.go). Most of
// them only read what one shared run gave, because every run of the program
// starts the fake many times.
//
// The issue fixes the names in the data and leaves the page's wording and
// layout open. So a test of the page looks for a number, or for a change from
// one page to the next, and for as few words as it can.
//
// The name of this package ends in _test, so it sees the program from the
// outside only. The builder's own tests can sit beside it in package main.
package main_test

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"go/parser"
	"go/token"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

// root is the repo root. `go test` runs a test in the directory of its package.
const root = "../.."

// The two files that the program writes, relative to the repo root.
const (
	dataFile = "docs/metrics/data.jsonl"
	pageFile = "docs/metrics.md"
)

// fakeDirVariable tells this test program to act as `gh`.
const fakeDirVariable = "BUILD_METRICS_FAKE_GH_DIR"

// scratch is a directory for the program and the shared run.
var scratch string

// TestMain runs in place of the tests, and m.Run() runs them. It has a second
// job here. The fake `gh` must be a program of its own, and this test program
// is one already. So the fake is a two-line script that starts this program
// again with a variable set, and then TestMain acts as `gh` and runs no test.
func TestMain(m *testing.M) {
	if dir := os.Getenv(fakeDirVariable); dir != "" {
		os.Exit(fakeGH(dir, os.Args[1:]))
	}
	var err error
	if scratch, err = os.MkdirTemp("", "build-metrics-"); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	code := m.Run()
	os.RemoveAll(scratch)
	os.Exit(code)
}

// buildProgram builds the program and returns its path. sync.OnceValues turns
// a function with two results into one that does its work the first time and
// gives the same results ever after, however many tests call it.
var buildProgram = sync.OnceValues(func() (string, error) {
	// Reading the source tells `go test` that these tests depend on it.
	// Without this, `go test` could reuse an old result after a change.
	files, err := filepath.Glob("*.go")
	if err != nil {
		return "", err
	}
	for _, file := range files {
		if _, err := os.ReadFile(file); err != nil {
			return "", err
		}
	}
	bin := filepath.Join(scratch, "build-metrics")
	cmd := exec.Command("go", "build", "-o", bin, ".")
	// Use the Go that is installed, and never download anything.
	cmd.Env = append(os.Environ(), "GOTOOLCHAIN=local", "GOPROXY=off")
	if out, err := cmd.CombinedOutput(); err != nil {
		return "", fmt.Errorf("could not build scripts/build-metrics: %v\n%s", err, out)
	}
	return bin, nil
})

// workspace is a throwaway repository with a fake `gh` beside it.
type workspace struct {
	dir  string // the root of the repository
	fake string // the directory of the fake
	env  []string
}

// newWorkspace makes a workspace in dir. It is a git repository with the
// right remote, in case the program asks git which repository it is in.
func newWorkspace(dir string) (workspace, error) {
	ws := workspace{dir: filepath.Join(dir, "repo"), fake: filepath.Join(dir, "fake")}
	bin := filepath.Join(dir, "bin")
	self, err := os.Executable()
	if err != nil {
		return ws, err
	}
	worldJSON, err := json.Marshal(makeWorld())
	if err != nil {
		return ws, err
	}
	script := fmt.Sprintf("#!/bin/sh\nexport %s='%s'\nexec '%s' \"$@\"\n", fakeDirVariable, ws.fake, self)
	for path, content := range map[string]string{
		filepath.Join(bin, "gh"):           script,
		filepath.Join(ws.fake, worldFile):  string(worldJSON),
		filepath.Join(ws.dir, "go.mod"):    "module github.com/AdamAkhlaq/factory-of-one\n\ngo 1.26\n",
		filepath.Join(ws.dir, "README.md"): "# Fixture\n",
	} {
		if err := writeFile(path, content); err != nil {
			return ws, err
		}
	}
	if err := os.Chmod(filepath.Join(bin, "gh"), 0o755); err != nil {
		return ws, err
	}

	// The program runs with this environment and nothing else. The proxy is
	// an address where nothing listens, so a request that does not go through
	// `gh` fails at once.
	const nowhere = "http://127.0.0.1:1"
	ws.env = []string{
		"PATH=" + bin + string(os.PathListSeparator) + os.Getenv("PATH"),
		"HOME=" + dir,
		"GIT_CONFIG_GLOBAL=" + os.DevNull,
		"GIT_CONFIG_SYSTEM=" + os.DevNull,
		"HTTP_PROXY=" + nowhere,
		"HTTPS_PROXY=" + nowhere,
	}
	for _, args := range [][]string{
		{"init", "--quiet", "--initial-branch=main"},
		{"remote", "add", "origin", "https://github.com/" + repoOwner + "/" + repoName + ".git"},
	} {
		cmd := exec.Command("git", args...)
		cmd.Dir, cmd.Env = ws.dir, ws.env
		if out, err := cmd.CombinedOutput(); err != nil {
			return ws, fmt.Errorf("git %v: %v\n%s", args, err, out)
		}
	}
	return ws, nil
}

// writeFile writes a file and makes the directories above it.
func writeFile(path, content string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(content), 0o644)
}

// run runs the program in the workspace. It returns what it printed, on both
// streams together, and its exit code.
func (ws workspace) run(extraEnv []string, args ...string) (string, int, error) {
	bin, err := buildProgram()
	if err != nil {
		return "", 0, err
	}
	cmd := exec.Command(bin, args...)
	cmd.Dir = ws.dir
	cmd.Env = append(slices.Clone(ws.env), extraEnv...)
	out, err := cmd.CombinedOutput()
	// A non-zero exit comes back as an *exec.ExitError. Any other error means
	// the program could not be started at all.
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		return string(out), exitErr.ExitCode(), nil
	}
	return string(out), 0, err
}

// read returns a file of the workspace's repository, or "" if there is none.
func (ws workspace) read(path string) string {
	data, _ := os.ReadFile(filepath.Join(ws.dir, path))
	return string(data)
}

// logged returns the lines in one of the fake's logs.
func (ws workspace) logged(file string) []string {
	data, _ := os.ReadFile(filepath.Join(ws.fake, file))
	if len(data) == 0 {
		return nil // Split would give one empty line
	}
	return strings.Split(strings.TrimSuffix(string(data), "\n"), "\n")
}

// collection is what one full run of the program gave.
type collection struct {
	ws    workspace
	out   string // what it printed
	calls int    // how many times it ran gh
	data  string
	page  string
	raw   map[int]string // the lines of the data by pull request
	lines map[int]object // the same lines, read as JSON
}

// collect runs the program once on the made-up GitHub, for every test.
var collect = sync.OnceValues(func() (collection, error) {
	ws, err := newWorkspace(filepath.Join(scratch, "shared"))
	if err != nil {
		return collection{}, err
	}
	out, code, err := ws.run(nil)
	if err != nil {
		return collection{}, err
	}
	// A refused request is the more useful news, so it goes first.
	if refused := ws.logged(refusedFile); len(refused) > 0 {
		return collection{}, fmt.Errorf("the fake gh refused %d requests, the first of them:\n%s", len(refused), refused[0])
	}
	if code != 0 {
		return collection{}, fmt.Errorf("exit code = %d, want 0\n%s", code, out)
	}
	c := collection{ws: ws, out: out, calls: len(ws.logged(callsFile)), data: ws.read(dataFile), page: ws.read(pageFile)}
	c.raw, c.lines, err = readLines(c.data)
	return c, err
})

// collected returns the shared run, and stops the test if it went wrong.
func collected(t *testing.T) collection {
	t.Helper()
	c, err := collect()
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// readLines reads the data: one JSON object on each line, with a number in pr.
func readLines(data string) (map[int]string, map[int]object, error) {
	raw, lines := map[int]string{}, map[int]object{}
	scanner := bufio.NewScanner(strings.NewReader(data))
	scanner.Buffer(nil, len(data)+1) // no line is too long
	for scanner.Scan() {
		var line object
		if err := json.Unmarshal(scanner.Bytes(), &line); err != nil {
			return nil, nil, fmt.Errorf("a line of the data is not a JSON object: %v\n%s", err, scanner.Text())
		}
		number, ok := line["pr"].(float64)
		if !ok {
			return nil, nil, fmt.Errorf("pr is %v, want a number\n%s", line["pr"], scanner.Text())
		}
		if _, twice := lines[int(number)]; twice {
			return nil, nil, fmt.Errorf("pull request %v has more than one line", number)
		}
		raw[int(number)], lines[int(number)] = scanner.Text(), line
	}
	return raw, lines, scanner.Err()
}

// render writes the given lines as the data file of an empty directory, runs
// the program with -render there and returns the page.
//
// The directory has no git repository, and its `gh` fails and leaves a note.
// So the page can only come from the data file.
func render(t *testing.T, lines ...string) string {
	t.Helper()
	dir := t.TempDir()
	note := filepath.Join(dir, "gh-was-run")
	data := strings.Join(lines, "\n") + "\n"
	for path, content := range map[string]string{
		filepath.Join(dir, "bin", "gh"):      "#!/bin/sh\n: > '" + note + "'\nexit 1\n",
		filepath.Join(dir, "repo", dataFile): data,
	} {
		if err := writeFile(path, content); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Chmod(filepath.Join(dir, "bin", "gh"), 0o755); err != nil {
		t.Fatal(err)
	}
	ws := workspace{dir: filepath.Join(dir, "repo"), env: []string{
		"PATH=" + filepath.Join(dir, "bin") + string(os.PathListSeparator) + os.Getenv("PATH"),
		"HOME=" + dir,
	}}
	out, code, err := ws.run(nil, "-render")
	if err != nil {
		t.Fatal(err)
	}
	if code != 0 {
		t.Fatalf("-render: exit code = %d, want 0\n%s", code, out)
	}
	if _, err := os.Stat(note); err == nil {
		t.Errorf("-render ran gh")
	}
	if got := ws.read(dataFile); got != data {
		t.Errorf("-render changed the data file")
	}
	page := ws.read(pageFile)
	if page == "" {
		t.Fatalf("-render wrote no page\n%s", out)
	}
	return page
}

// rawLines returns the data lines of some pull requests, in the given order.
func (c collection) rawLines(t *testing.T, numbers ...int) []string {
	t.Helper()
	var lines []string
	for _, n := range numbers {
		if c.raw[n] == "" {
			t.Fatalf("the data has no line for pull request %d", n)
		}
		lines = append(lines, c.raw[n])
	}
	return lines
}

// fields are the names that every line of the data must have.
var fields = []string{
	"pr", "issue", "title", "stage", "risk", "started_from",
	"issue_opened_at", "opened_at", "merged_at", "additions", "deletions",
	"build_attempts", "review_rounds", "needs_human",
	"reviewer_a_blockers", "reviewer_b_blockers", "stops",
	"ci_first_push_passed", "ci_job_seconds", "tokens", "cost_usd",
}

// checkShape reports what is wrong with the shape of some data: a field that
// is missing, the word "unknown" in place of null, or lines out of order.
func checkShape(t *testing.T, data string) {
	t.Helper()
	_, lines, err := readLines(data)
	if err != nil {
		t.Fatal(err)
	}
	// slices.Sorted puts the keys in order. A map gives them in any order.
	for _, number := range slices.Sorted(maps.Keys(lines)) {
		for _, name := range fields {
			value, ok := lines[number][name]
			if !ok {
				t.Errorf("pull request %d: the line has no field %q", number, name)
			}
			if value == unknown {
				t.Errorf("pull request %d: %s is the text \"unknown\", want null", number, name)
			}
		}
	}
	if len(lines) == 0 {
		t.Errorf("the data has no lines")
	}
	last := 0
	for _, text := range strings.Split(strings.TrimSpace(data), "\n") {
		// Unmarshal fills in the fields that the struct has and skips the rest.
		var line struct {
			PR int `json:"pr"`
		}
		if err := json.Unmarshal([]byte(text), &line); err != nil {
			t.Errorf("a line of the data cannot be read: %v", err)
		}
		if line.PR <= last {
			t.Errorf("pull request %d comes after %d, want the lines in order of their number", line.PR, last)
		}
		last = line.PR
	}
}

// count returns how many things a value stands for: a number is itself, and a
// list has its length. The issue does not say whether stops is a count or a
// list. Anything else, such as nil, is returned unchanged.
func count(value any) any {
	if list, ok := value.([]any); ok {
		return float64(len(list))
	}
	return value
}

// single unpacks a list that holds one item. The issue does not say whether
// ci_job_seconds is a number or holds one number for each run.
func single(value any) any {
	if list, ok := value.([]any); ok && len(list) == 1 {
		return list[0]
	}
	return value
}

// Criteria 1, 4 and 7: one run writes both files. The data has one line for
// each merged pull request, in order of its number, with every field. Pull
// requests that are open or were closed without merging are left out.
//
// The made-up GitHub has 101 pull requests that were closed without merging.
// They stand between the merged ones, so a program that reads only the first
// page of the list misses some.
func TestWritesOneLineForEachMergedPullRequest(t *testing.T) {
	t.Parallel()
	c := collected(t)
	if c.page == "" {
		t.Errorf("the run wrote no %s", pageFile)
	}
	checkShape(t, c.data)

	var want []int
	for _, p := range makeWorld().Pulls {
		if p.Merged {
			want = append(want, p.Number)
		}
	}
	slices.Sort(want)
	if got := slices.Sorted(maps.Keys(c.lines)); !slices.Equal(got, want) {
		t.Errorf("the data has lines for the pull requests %v, want the merged ones, %v", got, want)
	}
}

// Criteria 4 and 6: what GitHub knows is right on every line, with or without
// a run record.
func TestFactsFromGitHub(t *testing.T) {
	t.Parallel()
	c := collected(t)
	for _, p := range makeWorld().Pulls {
		line, ok := c.lines[p.Number]
		if !p.Merged || !ok {
			continue // TestWritesOneLineForEachMergedPullRequest covers these
		}
		for name, want := range map[string]any{
			"title":     p.Title,
			"additions": float64(p.Additions),
			"deletions": float64(p.Deletions),
		} {
			if line[name] != want {
				t.Errorf("pull request %d: %s = %v, want %v", p.Number, name, line[name], want)
			}
		}
		times := map[string]string{"opened_at": p.OpenedAt, "merged_at": p.ClosedAt}
		// The issue may be unknown when there is no record, although the text
		// "Closes #n" names it. If the line has an issue, its time must fit.
		if number, ok := line["issue"].(float64); ok {
			times["issue_opened_at"] = openedAt(int(number))
		} else if line["issue_opened_at"] != nil {
			t.Errorf("pull request %d: issue_opened_at = %v without an issue", p.Number, line["issue_opened_at"])
		}
		for name, want := range times {
			got, err := time.Parse(time.RFC3339, fmt.Sprint(line[name]))
			if err != nil || !got.Equal(parseTime(want)) {
				t.Errorf("pull request %d: %s = %v, want %s", p.Number, name, line[name], want)
			}
		}
	}
}

// Criterion 4: what the run record says reaches the data. This covers the
// fields whose place in the record is written down in docs/process.md and
// docs/architecture.md. A zero and a false in the record stay zero and false.
//
// One of the records stands below another JSON block, and one has Windows
// line endings. GitHub itself knows needs_human, from the label.
func TestFactsFromTheRunRecord(t *testing.T) {
	t.Parallel()
	c := collected(t)
	for number, want := range wantLines {
		line := c.lines[number]
		got := wantLine{
			issue: line["issue"], stage: line["stage"], risk: line["risk"], startedFrom: line["started_from"],
			buildAttempts: line["build_attempts"], reviewRounds: line["review_rounds"],
			stops: count(line["stops"]), firstPushPassed: line["ci_first_push_passed"],
		}
		// A type assertion with two results does not panic. human is false
		// when the value is no bool, and ok says so.
		human, ok := line["needs_human"].(bool)
		if got.needsHuman = human; !ok {
			t.Errorf("pull request %d: needs_human = %v, want true or false", number, line["needs_human"])
		}
		// Structs can be compared with != when all their fields can.
		if got != want {
			t.Errorf("pull request %d:\n got %+v\nwant %+v", number, got, want)
		}
	}
}

// Criteria 4 and 5: the blockers, the job seconds, the tokens and the cost.
// No file fixes their place in the record. So the same facts are there in
// several shapes, and a shape that the program does not know must give null.
// See shapePulls in world_test.go.
func TestValuesWhosePlaceIsNotFixed(t *testing.T) {
	t.Parallel()
	c := collected(t)
	pulls := shapePulls()
	for name, want := range map[string]float64{
		"reviewer_a_blockers": shapeBlockersA,
		"reviewer_b_blockers": shapeBlockersB,
		"tokens":              shapeTokens,
		"cost_usd":            shapeCost,
		"ci_job_seconds":      0, // each pull request has its own
	} {
		read := 0
		for _, p := range pulls {
			want := want
			if name == "ci_job_seconds" {
				want = float64(p.Runs[0].Seconds)
			}
			switch got := single(c.lines[p.Number][name]); got {
			case want:
				read++
			case nil:
			default:
				t.Errorf("pull request %d: %s = %v, want %v, or null if the program does not know this shape", p.Number, name, got, want)
			}
		}
		if read == 0 {
			t.Errorf("%s is null for every shape of record that the tests know. If the real records use another shape, add it to shapePulls", name)
		}
	}
}

// fromRecord are the fields that only a run record can fill in.
var fromRecord = []string{
	"stage", "started_from", "build_attempts", "review_rounds",
	"reviewer_a_blockers", "reviewer_b_blockers", "stops", "tokens", "cost_usd",
}

// Criterion 5: a value that the record does not hold, or calls "unknown", is
// null. It is never zero, and never an empty list.
func TestUnknownIsNull(t *testing.T) {
	t.Parallel()
	c := collected(t)
	wantNull := func(number int, names ...string) {
		t.Helper()
		for _, name := range names {
			if got := c.lines[number][name]; got != nil {
				t.Errorf("pull request %d: %s = %v, want null", number, name, got)
			}
		}
	}
	// Every value is "unknown". GitHub has no CI run for it either.
	wantNull(prUnknown, fromRecord...)
	wantNull(prUnknown, "risk", "ci_first_push_passed", "ci_job_seconds")
	// The record is there and says nothing at all.
	wantNull(prEmpty, fromRecord...)
	wantNull(prEmpty, "risk", "ci_first_push_passed", "ci_job_seconds")
	// Inside the groups, single values are "unknown". Reviewer A found an
	// unknown number of blockers in round one and none in round two, so the
	// total is unknown. Two agents have unknown tokens.
	wantNull(prTwoRuns, "reviewer_a_blockers", "tokens", "cost_usd")
}

// Criterion 6: a merged pull request with no run record, or with one that is
// not valid JSON, still gets a line, and the program warns about it by number.
func TestPullRequestsWithoutARecord(t *testing.T) {
	t.Parallel()
	c := collected(t)
	for number, why := range map[int]string{
		prNoRecord: "the description has no record",
		prBadJSON:  "the record is not valid JSON",
		prNullBody: "there is no description",
	} {
		line, ok := c.lines[number]
		if !ok {
			t.Errorf("pull request %d has no line, although it was merged (%s)", number, why)
			continue
		}
		for _, name := range fromRecord {
			if line[name] != nil {
				t.Errorf("pull request %d: %s = %v, want null (%s)", number, name, line[name], why)
			}
		}
		if !regexp.MustCompile(fmt.Sprintf(`\b%d\b`, number)).MatchString(c.out) {
			t.Errorf("no warning names pull request %d (%s)\n%s", number, why, c.out)
		}
	}
}

// Criterion 2: the program reads GitHub only by running `gh api`, and only
// with read requests. The fake refuses anything else, and collect fails then.
// What is left is to see that the program did run it, and that the source
// holds no other way to the network.
//
// Criterion 13: the program uses the standard library and this module only.
func TestReadsGitHubOnlyThroughGh(t *testing.T) {
	t.Parallel()
	sources, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	for _, source := range sources {
		file, err := parser.ParseFile(token.NewFileSet(), source, nil, parser.ImportsOnly)
		if err != nil {
			t.Fatal(err)
		}
		for _, spec := range file.Imports {
			path, _ := strconv.Unquote(spec.Path.Value)
			// A path in the standard library has no dot in its first part. A
			// module from elsewhere starts with a host, such as github.com.
			first, _, _ := strings.Cut(path, "/")
			if strings.Contains(first, ".") && !strings.HasPrefix(path, "github.com/AdamAkhlaq/factory-of-one/") {
				t.Errorf("%s imports %s, want no dependency", source, path)
			}
			if path == "net" || path == "net/http" {
				t.Errorf("%s imports %s, want GitHub to be read through gh only", source, path)
			}
		}
	}
	if c := collected(t); c.calls == 0 {
		t.Errorf("the program never ran gh")
	}
}

// Criteria 3 and 8: a second run on the same data gives the same two files,
// byte for byte, and so does -render from the data alone.
//
// The second run has another time zone and writes over older files, because
// neither may leave a trace.
func TestSameDataGivesTheSameFiles(t *testing.T) {
	t.Parallel()
	c := collected(t)

	t.Run("second run", func(t *testing.T) {
		t.Parallel()
		ws, err := newWorkspace(t.TempDir())
		if err != nil {
			t.Fatal(err)
		}
		for _, file := range []string{dataFile, pageFile} {
			if err := writeFile(filepath.Join(ws.dir, file), "An older file.\n"); err != nil {
				t.Fatal(err)
			}
		}
		out, code, err := ws.run([]string{"TZ=Pacific/Auckland"})
		if err != nil || code != 0 {
			t.Fatalf("exit code = %d, error %v, want a clean run\n%s", code, err, out)
		}
		if ws.read(dataFile) != c.data {
			t.Errorf("the second run gave another %s", dataFile)
		}
		if ws.read(pageFile) != c.page {
			t.Errorf("the second run gave another %s", pageFile)
		}
	})
	t.Run("render", func(t *testing.T) {
		t.Parallel()
		if page := render(t, strings.TrimSuffix(c.data, "\n")); page != c.page {
			t.Errorf("-render gave another page than the run that wrote the data")
		}
	})
}

// Criterion 11: if `gh` fails, the program stops with an error that says what
// failed, and leaves both files as they were.
//
// In the second case every call works but the last one. A program that writes
// a file before it has read everything is caught there.
func TestStopsWhenGhFails(t *testing.T) {
	t.Parallel()
	c := collected(t)
	for name, from := range map[string]int{"the first call fails": 1, "the last call fails": c.calls} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			ws, err := newWorkspace(t.TempDir())
			if err != nil {
				t.Fatal(err)
			}
			if err := writeFile(filepath.Join(ws.fake, failFile), strconv.Itoa(from)); err != nil {
				t.Fatal(err)
			}
			const before = "What was here before.\n"
			for _, file := range []string{dataFile, pageFile} {
				if err := writeFile(filepath.Join(ws.dir, file), before); err != nil {
					t.Fatal(err)
				}
			}
			out, code, err := ws.run(nil)
			if err != nil {
				t.Fatal(err)
			}
			if code == 0 {
				t.Errorf("exit code = 0, want non-zero")
			}
			// What failed is the request, or what gh said about it.
			if !strings.Contains(out, fakeFailure) && !strings.Contains(out, "repos/") {
				t.Errorf("the error names neither the request nor what gh said\n%s", out)
			}
			for _, file := range []string{dataFile, pageFile} {
				if ws.read(file) != before {
					t.Errorf("%s changed, want it left as it was", file)
				}
			}
		})
	}
}

// Criterion 5: an unknown value is left out of every median and total. The
// page built from a null must differ from the page built from a zero. If the
// two were the same, the program would be counting the null as a zero.
func TestPageDoesNotCountUnknownAsZero(t *testing.T) {
	t.Parallel()
	c := collected(t)
	known := c.rawLines(t, prFull, prTwoRuns, prStageOne)
	withNull := render(t, append(known, c.rawLines(t, prUnknown)...)...)
	if !strings.Contains(strings.ToLower(withNull), unknown) {
		t.Errorf("the page never says \"unknown\", although one pull request has no values")
	}

	for _, name := range []string{
		"build_attempts", "review_rounds", "reviewer_a_blockers",
		"reviewer_b_blockers", "stops", "tokens", "cost_usd",
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			// maps.Clone copies the map, so the other subtests, which run at
			// the same time, do not see the change.
			line := maps.Clone(c.lines[prUnknown])
			line[name] = 0
			// If the program keeps a list here, zero is an empty list.
			if _, isList := c.lines[prStageOne][name].([]any); isList {
				line[name] = []any{}
			}
			changed, err := json.Marshal(line)
			if err != nil {
				t.Fatal(err)
			}
			// slices.Concat makes a new slice, so known stays as it is.
			if render(t, slices.Concat(known, []string{string(changed)})...) == withNull {
				t.Errorf("the page is the same for %s null and zero, so an unknown value counts as zero or %s is not on the page", name, name)
			}
		})
	}
}

// Criterion 5: the median of the job time leaves out the unknown values, and
// the page says how many pull requests it rests on.
//
// The median is on the page whatever its layout, because the brief asks for
// the p50 of the job time. The number of pull requests must be on the same
// line as the median.
func TestPageMedianLeavesOutUnknown(t *testing.T) {
	t.Parallel()
	c := collected(t)
	// The program may not know every shape of record, so take the first three
	// pull requests whose job time it knows. Each took longer than the one
	// before, so the second one is the median.
	var numbers []int
	var seconds []float64
	for _, p := range shapePulls() {
		if n, ok := single(c.lines[p.Number]["ci_job_seconds"]).(float64); ok && len(numbers) < 3 {
			numbers, seconds = append(numbers, p.Number), append(seconds, n)
		}
	}
	if len(numbers) < 3 {
		t.Fatalf("the data has the job time of %d of the %d pull requests in shapePulls, want 3 or more", len(numbers), len(shapePulls()))
	}
	page := render(t, c.rawLines(t, append([]int{prNoRecord, prUnknown}, numbers...)...)...)

	median := regexp.MustCompile(fmt.Sprintf(`\b%v(\.0+)?\b`, seconds[1]))
	three := regexp.MustCompile(`(?i)\b(3|three)\b`)
	for _, line := range strings.Split(page, "\n") {
		if median.MatchString(line) && three.MatchString(median.ReplaceAllString(line, "")) {
			return
		}
	}
	t.Errorf("no line of the page gives the median job time, %v seconds, and says that it rests on 3 pull requests\n%s", seconds[1], page)
}

// Criterion 9: the page answers the seven questions in section 8 of the
// brief, and says which numbers are exact and which are estimated.
//
// The pattern for each question is the one or two words that an answer can
// hardly leave out. Whether the answers are good, and whether every single
// number is marked, is for a reviewer to judge.
func TestPageAnswersTheSevenQuestions(t *testing.T) {
	t.Parallel()
	page := collected(t).page
	for question, pattern := range map[string]string{
		"How fast does work move?":              `(?i)\b(fast|speed|quickly)\b`,
		"How often is the first attempt right?": `(?i)\bfirst (attempt|push|time)\b`,
		"Are the reviewers useful?":             `(?i)\breviewers?\b`,
		"How much needs the developer?":         `(?i)\bneed(s|ed)?\b.*\b(me|developer|human)\b`,
		"What does it cost?":                    `(?i)\bcosts?\b`,
		"Is CI fast?":                           `\bCI\b`,
		"Does yap help at the intent stage?":    `(?i)\byap\b`,
		"which numbers are exact":               `(?i)\bexact\b`,
		"which numbers are estimated":           `(?i)\bestimate[sd]?\b`,
		"the p50 of the job time":               `(?i)\b(p50|median)\b`,
		"the p95 of the job time":               `(?i)\b(p95|95th)\b`,
	} {
		if !regexp.MustCompile(pattern).MatchString(page) {
			t.Errorf("the page does not cover %q (looked for %s)", question, pattern)
		}
	}
}

// Criterion 9: token figures from before pull request 25 are not totals. The
// page says so, and neither the data nor the page adds them up.
func TestOldTokenFiguresAreNotAddedUp(t *testing.T) {
	t.Parallel()
	c := collected(t)

	// (?s) lets a dot match a line break. A paragraph ends at an empty line.
	said := false
	for _, paragraph := range regexp.MustCompile(`\n\s*\n`).Split(c.page, -1) {
		said = said || regexp.MustCompile(`(?i)\btokens?\b`).MatchString(paragraph) &&
			regexp.MustCompile(`\b25\b`).MatchString(paragraph) &&
			regexp.MustCompile(`(?is)\b(not|never)\b.*\b(totals?|add(ed)?|sum(med)?)\b`).MatchString(paragraph)
	}
	if !said {
		t.Errorf("the page does not say that token figures from before pull request 25 are not totals")
	}

	// The sums that nobody may make: those of the old figures alone, and the
	// old figures on top of all the newer ones.
	var newer float64
	for number, line := range c.lines {
		if n, ok := line["tokens"].(float64); ok && number >= 25 {
			newer += n
		}
	}
	sums := slices.Clone(forbiddenSum)
	for _, sum := range forbiddenSum {
		sums = append(sums, sum+int(newer))
	}
	// 803,333 and 803333 are the same number.
	plainPage := regexp.MustCompile(`(\d),(\d)`).ReplaceAllString(c.page, "$1$2")
	for _, sum := range sums {
		number := regexp.MustCompile(fmt.Sprintf(`\b%d\b`, sum))
		if number.MatchString(plainPage) {
			t.Errorf("the page holds %d, a sum of token figures that are not totals", sum)
		}
		for _, pr := range []int{prOld, prOldTrap} {
			if number.MatchString(c.raw[pr]) {
				t.Errorf("pull request %d: the data holds %d, a sum of token figures that are not totals", pr, sum)
			}
		}
	}
}

// stageRows returns, for each table of the page whose first column is the
// stage, how many rows it has below its heading.
func stageRows(page string) []int {
	var tables []int
	lines := strings.Split(page, "\n")
	heading := regexp.MustCompile(`(?i)^\s*\|[^|]*\bstage\b[^|]*\|`)
	divider := regexp.MustCompile(`^\s*\|[\s:|-]+$`)
	for i := 0; i+1 < len(lines); i++ {
		if !heading.MatchString(lines[i]) || !divider.MatchString(lines[i+1]) {
			continue
		}
		rows := 0
		for _, line := range lines[i+2:] {
			if !strings.HasPrefix(strings.TrimSpace(line), "|") {
				break
			}
			rows++
		}
		tables = append(tables, rows)
	}
	return tables
}

// Criterion 10: the page shows the trend by stage, in a table with one row
// for each stage. With one stage, that is one row.
func TestPageShowsTheTrendByStage(t *testing.T) {
	t.Parallel()
	c := collected(t)
	for name, tc := range map[string]struct {
		pulls []int
		rows  int
	}{
		"one stage":  {[]int{prFull, prTwoRuns}, 1},
		"two stages": {[]int{prFull, prTwoRuns, prStageOne, prLast}, 2},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			page := render(t, c.rawLines(t, tc.pulls...)...)
			if got := stageRows(page); !slices.Contains(got, tc.rows) {
				t.Errorf("the tables with the stage in the first column have %v rows, want one table with %d\n%s", got, tc.rows, page)
			}
		})
	}
}

// Criterion 12: `make check` fails when docs/metrics.md does not match
// docs/metrics/data.jsonl. This test is what makes it fail: it builds the
// page from the data in the repo and compares the two. `make check` runs it
// on every change, also when only docs changed.
//
// It also holds the data in the repo to the shape in criterion 4.
func TestCommittedPageMatchesCommittedData(t *testing.T) {
	t.Parallel()
	read := func(path string) string {
		t.Helper()
		data, err := os.ReadFile(filepath.Join(root, path))
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	data, page := read(dataFile), read(pageFile)
	checkShape(t, data)
	if render(t, strings.TrimSuffix(data, "\n")) != page {
		t.Errorf("%s does not match %s. Run: go run ./scripts/build-metrics -render", pageFile, dataFile)
	}
}

// Criterion 14: the docs index links to the page and no longer calls it
// planned, the roadmap shows the metrics as done, docs/process.md gives the
// command, and the changelog names it. Whether docs/process.md says clearly
// when to run the command is for a reviewer to judge.
func TestDocsNameTheMetrics(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ file, pattern, want string }{
		{"docs/README.md", `\]\((\./)?metrics\.md\)`, "a link to metrics.md"},
		{"docs/roadmap.md", `(?im)^\|[^|]*\bbuild metrics\b[^|]*\|\s*\**done\b`, "the build metrics as done"},
		{"docs/process.md", `go run \./scripts/build-metrics`, "the command"},
		{"CHANGELOG.md", `\bbuild-metrics\b`, "the command"},
	} {
		data, err := os.ReadFile(filepath.Join(root, tc.file))
		if err != nil {
			t.Fatal(err)
		}
		if !regexp.MustCompile(tc.pattern).Match(data) {
			t.Errorf("%s does not hold %s (looked for %s)", tc.file, tc.want, tc.pattern)
		}
		// Cut splits at the heading. What follows is the list of planned pages.
		_, planned, _ := strings.Cut(string(data), "\n## Planned pages")
		if strings.Contains(planned, "metrics.md") {
			t.Errorf("%s still lists metrics.md as a planned page", tc.file)
		}
	}
}
