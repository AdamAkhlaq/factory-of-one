// Acceptance tests for issue #1, criterion 6: the CI workflow.
//
// These tests read the workflow file; they cannot run it. The standard
// library has no YAML parser, so the file is read as indented lines. That is
// enough for a workflow written in plain block style: one "key: value" per
// line, nesting shown by indentation, no { } maps.
package scripts_test

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// yamlLines is a run of workflow lines, without comments or blank lines.
// Giving the slice its own type lets the helpers below be methods on it.
type yamlLines []string

// loadWorkflow reads the one workflow file. Criterion 6 asks for one workflow.
func loadWorkflow(t *testing.T) yamlLines {
	t.Helper()
	dir := filepath.Join(repoRoot(t), ".github", "workflows")
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 {
		t.Fatalf("found %d files in .github/workflows, want exactly one workflow", len(entries))
	}
	data, err := os.ReadFile(filepath.Join(dir, entries[0].Name()))
	if err != nil {
		t.Fatal(err)
	}
	var lines yamlLines
	for _, line := range strings.Split(string(data), "\n") {
		// Cut comments, so a pinned action can still name its version:
		// "uses: owner/action@<commit> # v1.2.3".
		if i := strings.Index(line, " #"); i >= 0 {
			line = line[:i]
		}
		line = strings.TrimRight(line, " \t\r")
		if line == "" || strings.HasPrefix(strings.TrimSpace(line), "#") {
			continue
		}
		lines = append(lines, line)
	}
	return lines
}

// indent is the column where a line's text starts. The dash of a list item
// counts as indentation, so "- uses: x" and the "  with:" below it line up.
func indent(line string) int {
	return len(line) - len(strings.TrimLeft(line, " -"))
}

// split breaks "key: value" in two and drops any quotes around either part.
func split(line string) (key, value string) {
	key, value, _ = strings.Cut(strings.TrimLeft(line, " -"), ":")
	return strings.Trim(key, `"'`), strings.Trim(strings.TrimSpace(value), `"'`)
}

// under returns the lines nested below the first line whose key is name.
func (y yamlLines) under(name string) yamlLines {
	for i, line := range y {
		if key, _ := split(line); key != name {
			continue
		}
		end := i + 1
		for end < len(y) && indent(y[end]) > indent(line) {
			end++
		}
		return y[i+1 : end]
	}
	return nil
}

// keys lists the keys at the top level of y, in file order.
func (y yamlLines) keys() []string {
	var keys []string
	for _, line := range y {
		if indent(line) == indent(y[0]) {
			key, _ := split(line)
			keys = append(keys, key)
		}
	}
	return keys
}

// get returns the value of the key called name at the top level of y.
func (y yamlLines) get(name string) (value string, ok bool) {
	for _, line := range y {
		if key, value := split(line); key == name && indent(line) == indent(y[0]) {
			return value, true
		}
	}
	return "", false
}

// all returns the value of every key called name, at any depth.
func (y yamlLines) all(name string) []string {
	var values []string
	for _, line := range y {
		if key, value := split(line); key == name {
			values = append(values, value)
		}
	}
	return values
}

// It runs on pull requests to main and on pushes to main, and on nothing
// else. Section 6 of the brief also rules out path filters, because a
// required check that never reports blocks the merge.
func TestWorkflowTriggers(t *testing.T) {
	t.Parallel()
	on := loadWorkflow(t).under("on")

	events := on.keys()
	slices.Sort(events)
	if !slices.Equal(events, []string{"pull_request", "push"}) {
		t.Errorf("events = %v, want pull_request and push only", events)
	}
	// Each event may hold one thing only: the branch filter for main, written
	// as "branches: [main]" or as a "- main" line. That also rules out paths.
	onlyMain := regexp.MustCompile(`^\s*branches:\s*(\[\s*main\s*\]|-\s*main)\s*$`)
	for _, event := range []string{"pull_request", "push"} {
		block := strings.Join(on.under(event), " ")
		block = strings.NewReplacer(`"`, "", `'`, "").Replace(block)
		if !onlyMain.MatchString(block) {
			t.Errorf("%s is set to %q, want only branches: [main]", event, block)
		}
	}
}

// One job named check, on one hosted Linux runner, with a 2-minute hard stop.
func TestWorkflowJob(t *testing.T) {
	t.Parallel()
	jobs := loadWorkflow(t).under("jobs")

	if got := jobs.keys(); !slices.Equal(got, []string{"check"}) {
		t.Fatalf("jobs = %v, want one job named check", got)
	}
	job := jobs.under("check")
	// GitHub reports a job under its `name` if it has one, so that must not
	// say anything else.
	if name, ok := job.get("name"); ok && name != "check" {
		t.Errorf("job name = %q, want check", name)
	}
	if got, _ := job.get("runs-on"); !regexp.MustCompile(`^ubuntu-[a-z0-9.-]+$`).MatchString(got) {
		t.Errorf("runs-on = %q, want one GitHub-hosted Ubuntu runner", got)
	}
	if got, _ := job.get("timeout-minutes"); got != "2" {
		t.Errorf("job timeout-minutes = %q, want 2", got)
	}
	for _, key := range job.keys() {
		if key == "strategy" || key == "container" || key == "services" {
			t.Errorf("job has %q, want no matrix, containers or services", key)
		}
	}
}

// A read-only token, and superseded pull request runs cancelled.
func TestWorkflowPermissionsAndConcurrency(t *testing.T) {
	t.Parallel()
	wf := loadWorkflow(t)

	if len(wf.all("permissions")) == 0 {
		t.Errorf("no permissions key, so the token is not limited to read-only")
	}
	for _, line := range wf {
		if _, value := split(line); value == "write" || value == "write-all" {
			t.Errorf("%q grants write access, want a read-only token", strings.TrimSpace(line))
		}
	}

	concurrency := wf.under("concurrency")
	if _, ok := concurrency.get("group"); !ok {
		t.Errorf("no concurrency group, so newer runs cannot replace older ones")
	}
	// Either always true, or an expression such as "only on pull requests".
	if got, _ := concurrency.get("cancel-in-progress"); got != "true" && !strings.HasPrefix(got, "${{") {
		t.Errorf("cancel-in-progress = %q, want superseded runs cancelled", got)
	}
}

// It only checks out the code, restores the cache and runs `make check`.
// The checkout is shallow, the Go on the runner is used as it is, the cache
// key covers go.mod and go.sum, and every action is pinned to a commit.
func TestWorkflowSteps(t *testing.T) {
	t.Parallel()
	steps := loadWorkflow(t).under("jobs").under("check").under("steps")

	// Allowing only these two actions also rules out actions/setup-go.
	// A full commit ID is 40 hex digits; a tag or branch name is not a pin.
	allowed := regexp.MustCompile(`^actions/(checkout|cache(/restore|/save)?)@[0-9a-f]{40}$`)
	var checkouts, caches int
	for _, uses := range steps.all("uses") {
		if !allowed.MatchString(uses) {
			t.Errorf("uses %q, want only actions/checkout and actions/cache, each pinned to a full commit ID", uses)
		}
		if strings.HasPrefix(uses, "actions/checkout@") {
			checkouts++
		}
		if strings.HasPrefix(uses, "actions/cache") {
			caches++
		}
	}
	if checkouts != 1 || caches == 0 {
		t.Errorf("found %d checkout and %d cache steps, want one checkout and a cache", checkouts, caches)
	}

	// fetch-depth 0 means full history. Leaving it out means depth 1.
	for _, depth := range steps.all("fetch-depth") {
		if n, err := strconv.Atoi(depth); err != nil || n < 1 {
			t.Errorf("fetch-depth = %q, want a shallow checkout", depth)
		}
	}

	var hashed string
	for _, line := range steps {
		if strings.Contains(line, "hashFiles(") {
			hashed += line
		}
	}
	for _, file := range []string{"go.mod", "go.sum"} {
		if !strings.Contains(hashed, file) {
			t.Errorf("the cache key does not hash %s", file)
		}
	}

	// Collect every shell command. A run step is either "run: command" or
	// "run: |" followed by indented lines.
	var commands []string
	for i, line := range steps {
		key, value := split(line)
		if key != "run" {
			continue
		}
		if value != "" && !strings.HasPrefix(value, "|") && !strings.HasPrefix(value, ">") {
			commands = append(commands, value)
			continue
		}
		for _, next := range steps[i+1:] {
			if indent(next) <= indent(line) {
				break
			}
			commands = append(commands, strings.TrimSpace(next))
		}
	}
	// `make check` is the only entry point: CI must not run Go checks itself.
	goCheck := regexp.MustCompile(`\b(gofmt|go\s+(fmt|vet|test|build|run|install))\b`)
	makeChecks := 0
	for _, command := range commands {
		if command == "make check" {
			makeChecks++
		} else if goCheck.MatchString(command) {
			t.Errorf("step runs %q, want Go checks to run only through make check", command)
		}
	}
	if makeChecks != 1 {
		t.Errorf("found %d steps that run exactly `make check`, want one", makeChecks)
	}
}
