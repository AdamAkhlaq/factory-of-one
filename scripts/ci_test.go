// Acceptance tests for issue #1, criterion 6: the CI workflow, with the detail
// added by the amendment in the issue comment of 2026-12-30.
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

// child is like under, but it only looks at keys at the top level of y. Use
// it where the same key can also appear deeper down, as env can.
func (y yamlLines) child(name string) yamlLines {
	for i, line := range y {
		if key, _ := split(line); key == name && indent(line) == indent(y[0]) {
			return y[i:].under(name)
		}
	}
	return nil
}

// items splits a list, such as the steps of a job, into its items. An item
// starts at each line whose dash stands in the same column as the first dash.
func (y yamlLines) items() []yamlLines {
	// dash gives the column of a line's leading dash, or -1 if it has none.
	dash := func(line string) int {
		trimmed := strings.TrimLeft(line, " ")
		if !strings.HasPrefix(trimmed, "-") {
			return -1
		}
		return len(line) - len(trimmed)
	}
	if len(y) == 0 || dash(y[0]) < 0 {
		return nil // not a list
	}
	var items []yamlLines
	for _, line := range y {
		if dash(line) == dash(y[0]) {
			items = append(items, nil) // start the next item
		}
		last := len(items) - 1
		items[last] = append(items[last], line)
	}
	return items
}

// commands returns every shell command in y. A run step is either
// "run: command" or "run: |" followed by indented lines.
func (y yamlLines) commands() []string {
	var commands []string
	for i, line := range y {
		key, value := split(line)
		if key != "run" {
			continue
		}
		if value != "" && !strings.HasPrefix(value, "|") && !strings.HasPrefix(value, ">") {
			commands = append(commands, value)
			continue
		}
		for _, next := range y[i+1:] {
			if indent(next) <= indent(line) {
				break
			}
			commands = append(commands, strings.TrimSpace(next))
		}
	}
	return commands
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

// list returns the items of the list under the key called name, at the top
// level of y. YAML has two ways to write a list, and both are read: on one
// line, as "types: [opened, edited]", or as one "- opened" line for each item.
func (y yamlLines) list(name string) []string {
	value, ok := y.get(name)
	if !ok {
		return nil
	}
	var items []string
	if value == "" {
		for _, line := range y.child(name) {
			items = append(items, strings.Trim(strings.TrimLeft(line, " -"), `"'`))
		}
		return items
	}
	value = strings.TrimSuffix(strings.TrimPrefix(value, "["), "]")
	for _, item := range strings.Split(value, ",") {
		items = append(items, strings.Trim(strings.TrimSpace(item), `"'`))
	}
	return items
}

// It runs on pull requests to main and on pushes to main, and on nothing
// else. Section 6 of the brief also rules out path filters, because a
// required check that never reports blocks the merge.
//
// Issue #10, criterion 11: a pull request also starts the check when its
// title or description is edited, so a title cannot be made wrong after the
// check passed. GitHub calls that activity "edited". By default a pull
// request starts a workflow when it is opened, pushed to ("synchronize") or
// reopened. Adding "edited" means listing all four under "types".
func TestWorkflowTriggers(t *testing.T) {
	t.Parallel()
	on := loadWorkflow(t).under("on")

	events := on.keys()
	slices.Sort(events)
	if !slices.Equal(events, []string{"pull_request", "push"}) {
		t.Errorf("events = %v, want pull_request and push only", events)
	}
	// Each event may hold only what is listed here. That rules out paths.
	allowed := map[string][]string{
		"pull_request": {"branches", "types"},
		"push":         {"branches"},
	}
	for _, event := range []string{"pull_request", "push"} {
		if !slices.Contains(events, event) {
			continue // the event is missing, which is reported above
		}
		// An event with nothing under it has no branch filter, so it would
		// start the check on every branch. The checks below refuse that.
		block := on.under(event)
		keys := block.keys()
		slices.Sort(keys)
		if !slices.Equal(keys, allowed[event]) {
			t.Errorf("%s holds %v, want only %v", event, keys, allowed[event])
		}
		if got := block.list("branches"); !slices.Equal(got, []string{"main"}) {
			t.Errorf("%s branches = %v, want only main", event, got)
		}
	}

	types := on.under("pull_request").list("types")
	slices.Sort(types)
	if want := []string{"edited", "opened", "reopened", "synchronize"}; !slices.Equal(types, want) {
		t.Errorf("pull_request types = %v, want exactly %v, in any order", types, want)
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

// jobSteps returns the steps of the check job, one yamlLines for each step.
func jobSteps(t *testing.T) []yamlLines {
	t.Helper()
	return loadWorkflow(t).under("jobs").under("check").under("steps").items()
}

// It only checks out the code, restores and saves the cache, and runs `make check`. The
// amendment allows one more step, to read the runner's Go version for the
// cache key; TestWorkflowGoVersionStep looks at that one. The Go on the
// runner is used as it is, and every action is pinned to a commit.
func TestWorkflowSteps(t *testing.T) {
	t.Parallel()
	steps := jobSteps(t)

	// Allowing only these two actions also rules out actions/setup-go.
	// A full commit ID is 40 hex digits; a tag or branch name is not a pin.
	allowed := regexp.MustCompile(`^actions/(checkout|cache(/restore|/save)?)@[0-9a-f]{40}$`)
	// `make check` is the only entry point: CI must not run Go checks itself.
	goCheck := regexp.MustCompile(`\b(gofmt|go\s+(fmt|vet|test|build|run|install))\b`)

	var checkouts, caches, makeChecks, extraSteps int
	for _, step := range steps {
		// A step either uses an action or runs shell commands.
		if uses, ok := step.get("uses"); ok {
			if !allowed.MatchString(uses) {
				t.Errorf("uses %q, want only actions/checkout and actions/cache, each pinned to a full commit ID", uses)
			}
			if strings.HasPrefix(uses, "actions/checkout@") {
				checkouts++
			}
			if strings.HasPrefix(uses, "actions/cache") {
				caches++
			}
			continue
		}
		commands := step.commands()
		if !slices.Contains(commands, "make check") {
			extraSteps++
		}
		for _, command := range commands {
			if command == "make check" {
				makeChecks++
			} else if goCheck.MatchString(command) {
				t.Errorf("step runs %q, want Go checks to run only through make check", command)
			}
		}
	}
	if checkouts != 1 || caches == 0 {
		t.Errorf("found %d checkout and %d cache steps, want one checkout and a cache", checkouts, caches)
	}
	if makeChecks != 1 {
		t.Errorf("found %d steps that run exactly `make check`, want one", makeChecks)
	}
	if extraSteps > 1 {
		t.Errorf("found %d run steps besides `make check`, want at most one, to read the Go version", extraSteps)
	}
}

// Amendment: the checkout depth is exactly 2. That is the merge commit of a
// pull request and its parents. With depth 1 the first parent is missing, so
// the docs-only fast path would stop working in CI without any sign. Leaving
// fetch-depth out means depth 1, and 0 means the full history.
func TestWorkflowCheckoutDepth(t *testing.T) {
	t.Parallel()
	for _, step := range jobSteps(t) {
		uses, _ := step.get("uses")
		if !strings.HasPrefix(uses, "actions/checkout@") {
			continue
		}
		if got := step.under("with").all("fetch-depth"); !slices.Equal(got, []string{"2"}) {
			t.Errorf("checkout fetch-depth = %q, want exactly 2", got)
		}
		return
	}
	t.Errorf("no checkout step found")
}

// goVersionStep finds the two steps that the cache key ties together: the
// first cache step, and the one run step that is not `make check`. It returns
// their positions in steps, or -1 for a step that is missing.
func goVersionStep(steps []yamlLines) (versionAt, cacheAt int) {
	versionAt, cacheAt = -1, -1
	for i, step := range steps {
		uses, isAction := step.get("uses")
		switch {
		case isAction && strings.HasPrefix(uses, "actions/cache") && cacheAt < 0:
			cacheAt = i
		case !isAction && !slices.Contains(step.commands(), "make check") && versionAt < 0:
			versionAt = i
		}
	}
	return versionAt, cacheAt
}

// Amendment: the cache key holds the Go version as well as the hash of go.mod
// and go.sum. The Go version is the runner's own, so a step has to read it
// before the cache step and hand it on.
//
// A step hands a value on in one of two ways. It writes "name=value" to the
// file $GITHUB_OUTPUT, and later steps read ${{ steps.<id>.outputs.name }}.
// Or it writes to $GITHUB_ENV, and later steps read ${{ env.name }}.
func TestWorkflowCacheKey(t *testing.T) {
	t.Parallel()
	steps := jobSteps(t)
	versionAt, cacheAt := goVersionStep(steps)
	if cacheAt < 0 {
		t.Fatalf("no cache step found")
	}
	key, _ := steps[cacheAt].under("with").get("key")

	if !strings.Contains(key, "hashFiles(") {
		t.Errorf("cache key = %q, want it to hash go.mod and go.sum", key)
	}
	for _, file := range []string{"go.mod", "go.sum"} {
		if !strings.Contains(key, file) {
			t.Errorf("cache key = %q, which does not hash %s", key, file)
		}
	}

	if versionAt < 0 {
		t.Fatalf("no step reads the runner's Go version, so the cache key cannot hold it")
	}
	if versionAt > cacheAt {
		t.Errorf("the Go version is read after the cache step, so the key cannot hold it")
	}
	version := steps[versionAt]
	script := strings.Join(version.commands(), "\n")

	id, _ := version.get("id")
	viaOutput := id != "" && strings.Contains(key, "steps."+id+".outputs.")
	viaEnv := false
	// FindStringSubmatch returns the whole match and then each bracketed
	// part, so m[1] is the variable name after "env.".
	if m := regexp.MustCompile(`\benv\.(\w+)`).FindStringSubmatch(key); m != nil {
		viaEnv = strings.Contains(script, m[1]) && strings.Contains(script, "GITHUB_ENV")
	}
	if !viaOutput && !viaEnv {
		t.Errorf("cache key = %q, want it to hold the Go version read by the step with id %q", key, id)
	}
}

// Amendment: the one extra step reads the runner's Go version. It runs no
// check (TestWorkflowSteps covers that for every step) and it must not
// download a toolchain, so GOTOOLCHAIN=local has to be in force for it.
func TestWorkflowGoVersionStep(t *testing.T) {
	t.Parallel()
	wf := loadWorkflow(t)
	job := wf.under("jobs").under("check")
	steps := job.under("steps").items()
	versionAt, _ := goVersionStep(steps)
	if versionAt < 0 {
		t.Skip("the workflow has no extra step; TestWorkflowCacheKey reports that")
	}
	version := steps[versionAt]
	script := strings.Join(version.commands(), "\n")

	// `go version` and `go env GOVERSION` both print the version.
	if !regexp.MustCompile(`\bgo\s+(version|env)\b`).MatchString(script) {
		t.Errorf("the extra step runs %q, want it only to read the Go version", script)
	}

	// The variable can be set for the whole workflow, for the job, for this
	// step, or inside the command itself.
	local := func(env yamlLines) bool {
		value, _ := env.get("GOTOOLCHAIN")
		return value == "local"
	}
	if !local(wf.child("env")) && !local(job.child("env")) && !local(version.child("env")) &&
		!strings.Contains(script, "GOTOOLCHAIN=local") {
		t.Errorf("GOTOOLCHAIN=local is not set for the step that reads the Go version, so it could download a toolchain")
	}
}
