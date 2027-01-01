// Acceptance tests for issue #53: every merge to main saves a fresh CI cache,
// and every pull request starts from the newest one. They cover criteria 1 to
// 5, with the detail from the plan: one step loads the cache on every run, and
// another saves it after `make check`, only on a push to main.
//
// Like the tests in ci_test.go, these read the workflow file; they cannot run
// it. To prove which cache a run would get, they fill in the names as GitHub
// would and then search a made-up list of saved caches by GitHub's rules:
// https://docs.github.com/en/actions/reference/workflows-and-actions/dependency-caching
//
// Parts of these criteria are held by older tests: TestWorkflowTriggers
// (pushes start the workflow on main only), TestWorkflowSteps (every action is
// pinned to a full commit ID) and TestWorkflowCacheKey (the name holds the Go
// version and a hash of go.mod and go.sum).
package scripts_test

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// The two halves of actions/cache. The plain action, "actions/cache@...", is
// left out on purpose: it saves by itself at the end of every job that did not
// find its exact name, pull requests included.
const (
	loadAction = "actions/cache/restore@"
	saveAction = "actions/cache/save@"
)

// cacheSteps is what the tests need to know about the cache in the workflow.
type cacheSteps struct {
	steps          []yamlLines
	loadAt, saveAt int // positions in steps
}

func (c cacheSteps) load() yamlLines { return c.steps[c.loadAt] }
func (c cacheSteps) save() yamlLines { return c.steps[c.saveAt] }

// findCacheSteps finds the one step that loads the cache and the one that
// saves it, and stops the test if the workflow does not hold exactly those.
func findCacheSteps(t *testing.T) cacheSteps {
	t.Helper()
	found := cacheSteps{steps: jobSteps(t)}
	var loads, saves int
	for i, step := range found.steps {
		uses, _ := step.get("uses")
		switch {
		case strings.HasPrefix(uses, loadAction):
			found.loadAt = i
			loads++
		case strings.HasPrefix(uses, saveAction):
			found.saveAt = i
			saves++
		case strings.HasPrefix(uses, "actions/cache"):
			t.Fatalf("a step uses %q, which also saves a cache on pull requests, want %s... to load and %s... to save", uses, loadAction, saveAction)
		}
	}
	if loads != 1 || saves != 1 {
		t.Fatalf("found %d steps that use %s... and %d that use %s..., want one of each", loads, loadAction, saves, saveAction)
	}
	return found
}

// lines returns the lines of text under the key called name, at the top level
// of y. The value is either on the key's own line or a "|" block below it.
func (y yamlLines) lines(t *testing.T, name string) []string {
	t.Helper()
	value, _ := y.get(name)
	switch {
	case strings.HasPrefix(value, ">"):
		// YAML joins the lines of a ">" block into one long line.
		t.Fatalf("%s uses %q, which joins its lines into one, want \"|\"", name, value)
	case value != "" && !strings.HasPrefix(value, "|"):
		return []string{value}
	}
	var lines []string
	for _, line := range y.child(name) {
		lines = append(lines, strings.TrimSpace(line))
	}
	return lines
}

// ciRun is what one run of the workflow knows when it names a cache.
type ciRun struct {
	goVersion    string
	goMod, goSum string // what is in the two files
	commit       string
}

// commitID returns a made-up commit ID, 40 hex digits long and always the
// same for the same text.
func commitID(text string) string { return sha256Hex(text)[:40] }

// expressionPattern matches one ${{ ... }} and captures what is inside it.
var expressionPattern = regexp.MustCompile(`\$\{\{\s*(.*?)\s*\}\}`)

// name fills in the expressions in a cache name, as GitHub does for the given
// run. It knows only the expressions that a name needs, and stops the test at
// any other, so a new one cannot slip through unchecked.
func (c cacheSteps) name(t *testing.T, text string, run ciRun) string {
	t.Helper()
	versionAt, _ := goVersionStep(c.steps)
	if versionAt < 0 {
		t.Fatalf("no step reads the runner's Go version")
	}
	version := c.steps[versionAt]
	versionID, _ := version.get("id")
	versionScript := strings.Join(version.commands(), "\n")
	loadID, _ := c.load().get("id")

	return expressionPattern.ReplaceAllStringFunc(text, func(match string) string {
		expression := expressionPattern.FindStringSubmatch(match)[1]

		// A step can hand the Go version on in two ways. See
		// TestWorkflowCacheKey in ci_test.go.
		output, viaOutput := strings.CutPrefix(expression, "steps."+versionID+".outputs.")
		variable, viaEnv := strings.CutPrefix(expression, "env.")

		switch {
		case expression == "runner.os":
			return "Linux"
		case expression == "runner.arch":
			return "X64"
		case expression == "github.sha":
			return run.commit
		case strings.HasPrefix(expression, "hashFiles("):
			// The real function also gives 64 hex digits that change when
			// any of the files changes.
			var content string
			if strings.Contains(expression, "go.mod") {
				content += "go.mod: " + run.goMod + "\n"
			}
			if strings.Contains(expression, "go.sum") {
				content += "go.sum: " + run.goSum + "\n"
			}
			return sha256Hex(content)
		case versionID != "" && viaOutput && strings.Contains(versionScript, output+"="):
			return run.goVersion
		case viaEnv && strings.Contains(versionScript, variable+"=") && strings.Contains(versionScript, "GITHUB_ENV"):
			return run.goVersion
		case loadID != "" && expression == "steps."+loadID+".outputs.cache-primary-key":
			// The load step hands on the name it looked for, so that the
			// save step does not have to repeat it.
			key, _ := c.load().under("with").get("key")
			return c.name(t, key, run)
		}
		t.Fatalf("the cache name %q holds %s, which this test does not know, want only the runner, the Go version, hashFiles and github.sha", text, match)
		return ""
	})
}

// savedName is the name that a push to main saves its cache under.
func (c cacheSteps) savedName(t *testing.T, run ciRun) string {
	t.Helper()
	key, _ := c.save().under("with").get("key")
	if key == "" {
		t.Fatalf("the save step has no key")
	}
	return c.name(t, key, run)
}

// frozenName is the name from before this issue, without the commit. Such a
// cache may still be there after the change.
func frozenName(run ciRun) string {
	hash := sha256Hex("go.mod: " + run.goMod + "\ngo.sum: " + run.goSum + "\n")
	return fmt.Sprintf("go-Linux-%s-%s", run.goVersion, hash)
}

// loadedName is the cache that a run would load, or "" for none. saved holds
// the names of the caches on main, oldest first.
//
// GitHub looks for the exact name in "key" first. Then it takes "key" and each
// line of "restore-keys", in that order, as the start of a name. The first one
// that fits any cache wins, and among those it picks the newest.
func (c cacheSteps) loadedName(t *testing.T, saved []string, run ciRun) string {
	t.Helper()
	with := c.load().under("with")
	key, _ := with.get("key")
	if key == "" {
		t.Fatalf("the load step has no key")
	}
	key = c.name(t, key, run)
	if slices.Contains(saved, key) {
		return key
	}
	starts := []string{key}
	for _, line := range with.lines(t, "restore-keys") {
		starts = append(starts, c.name(t, line, run))
	}
	for _, start := range starts {
		// slices.Backward walks the list from its end: newest first.
		for _, name := range slices.Backward(saved) {
			if strings.HasPrefix(name, start) {
				return name
			}
		}
	}
	return ""
}

// Criterion 1: a push to main saves a cache under a name that no earlier run
// used. Nothing but the commit has to change between two merges, so the commit
// has to be in the name. The plan puts it at the end: GitHub compares names
// from the start, so anything after the commit could not be searched for.
func TestCacheSavedUnderNewName(t *testing.T) {
	t.Parallel()
	cache := findCacheSteps(t)

	first := ciRun{goVersion: "go1.26.0", goMod: "a", goSum: "b", commit: commitID("first")}
	second := first // a copy: assigning a struct copies its fields
	second.commit = commitID("second")

	one, two := cache.savedName(t, first), cache.savedName(t, second)
	if one == two {
		t.Errorf("two merges with the same go.mod, go.sum and Go version both save %q, want two names", one)
	}
	if !strings.HasSuffix(two, second.commit) {
		t.Errorf("the saved name is %q, want it to end with the commit %s", two, second.commit)
	}
}

// Criterion 1 and the plan: the save comes after `make check` has passed, so
// the cache holds what that run compiled, and a broken run saves nothing.
//
// GitHub skips a step when an earlier one failed, unless the earlier step has
// continue-on-error or the later one has a condition such as always().
// TestCacheSavedOnlyOnPush refuses such conditions.
func TestCacheSavedAfterCheck(t *testing.T) {
	t.Parallel()
	cache := findCacheSteps(t)

	checkAt := slices.IndexFunc(cache.steps, func(step yamlLines) bool {
		return slices.Contains(step.commands(), "make check")
	})
	if checkAt < 0 {
		t.Fatalf("no step runs `make check`")
	}
	if cache.loadAt > checkAt {
		t.Errorf("the cache is loaded after `make check`, want it before")
	}
	if cache.saveAt < checkAt {
		t.Errorf("the cache is saved before `make check`, want it after")
	}
	if value, ok := cache.steps[checkAt].get("continue-on-error"); ok {
		t.Errorf("the `make check` step has continue-on-error: %s, so a failed check would still save a cache", value)
	}
}

// Criterion 3: a pull request run never saves a cache. findCacheSteps refuses
// the plain actions/cache, so the save step is the only one that can save, and
// its condition has to ask for a push.
//
// Asking only for the branch is not enough. Editing the title of a merged pull
// request starts this workflow too, and GitHub's docs say that github.ref is
// then the branch it was merged into: main.
func TestCacheSavedOnlyOnPush(t *testing.T) {
	t.Parallel()
	cache := findCacheSteps(t)

	// This reads the line itself, because get drops quotes at the end of a
	// value, and here the last quote is part of the condition.
	var condition string
	for _, line := range cache.save() {
		if key, _ := split(line); key == "if" && indent(line) == indent(cache.save()[0]) {
			_, condition, _ = strings.Cut(line, ":")
		}
	}
	condition = strings.TrimSpace(condition)
	if condition == "" {
		t.Fatalf("the save step has no condition on its \"if\" line, so it would run for pull requests")
	}
	// Two ways to write the same thing: in double quotes, or in ${{ }}.
	condition = strings.Trim(condition, `"`)
	if m := expressionPattern.FindStringSubmatch(condition); m != nil && m[0] == condition {
		condition = m[1]
	}

	// Terms joined by && can only narrow a condition down. Each one has to be
	// on this list, which leaves out ||, ! and always().
	const push = "github.event_name == 'push'"
	harmless := regexp.MustCompile(`^(github\.ref == 'refs/heads/main'|github\.ref_name == 'main'|success\(\)|steps\.[\w-]+\.outputs\.cache-hit != 'true')$`)
	asksForPush := false
	for _, term := range strings.Split(condition, "&&") {
		term = strings.TrimSpace(term)
		if term == push {
			asksForPush = true
		} else if !harmless.MatchString(term) {
			t.Errorf("the save step runs if %q, and this test does not know %q, want %s", condition, term, push)
		}
	}
	if !asksForPush {
		t.Errorf("the save step runs if %q, want it to ask for %s", condition, push)
	}
}

// Criterion 2: every run loads a cache, and looks where the save step saves.
func TestCacheLoadedOnEveryRun(t *testing.T) {
	t.Parallel()
	cache := findCacheSteps(t)

	if value, ok := cache.load().get("if"); ok {
		t.Errorf("the load step has the condition %q, want it on every run", value)
	}
	with := cache.load().under("with")
	// The first stops the step from loading what it finds. The second fails a
	// run that finds nothing, such as the first one after a new Go version.
	for _, option := range []string{"lookup-only", "fail-on-cache-miss"} {
		if value, ok := with.get(option); ok && value != "false" {
			t.Errorf("the load step has %s: %s, want it left out", option, value)
		}
	}

	// GitHub loads a cache only if it was saved with the same paths, in the
	// same order. It gives no error when they differ, it just finds nothing.
	loaded, saved := with.lines(t, "path"), cache.save().under("with").lines(t, "path")
	if !slices.Equal(loaded, saved) {
		t.Errorf("the load step has the paths %q and the save step %q, want the same", loaded, saved)
	}
	if !slices.Contains(loaded, "~/.cache/go-build") {
		t.Errorf("the load step has the paths %q, want Go's build output, ~/.cache/go-build, among them", loaded)
	}
}

// Criteria 2 and 4: which of the caches on main a pull request run loads.
func TestCacheLoadsNewestForGoVersion(t *testing.T) {
	t.Parallel()
	cache := findCacheSteps(t)

	// main makes a push to main. Every one is its own commit.
	main := func(goVersion, goMod, goSum, commit string) ciRun {
		return ciRun{goVersion: goVersion, goMod: goMod, goSum: goSum, commit: commitID(commit)}
	}
	// The pull request in every case below, unless the case changes it.
	pr := main("go1.26.1", "mod", "sum", "pull request")

	cases := []struct {
		name   string
		frozen bool    // main also has the cache from before this issue
		pushes []ciRun // oldest first; each one saved a cache
		pr     ciRun
		want   int // the position in pushes of the cache to load, -1 for none
	}{
		{
			name:   "nothing changed",
			pushes: []ciRun{main("go1.26.1", "mod", "sum", "1"), main("go1.26.1", "mod", "sum", "2"), main("go1.26.1", "mod", "sum", "3")},
			pr:     pr,
			want:   2,
		},
		{
			name:   "the old frozen cache is still there",
			frozen: true,
			pushes: []ciRun{main("go1.26.1", "mod", "sum", "1"), main("go1.26.1", "mod", "sum", "2")},
			pr:     pr,
			want:   1,
		},
		{
			name:   "the pull request changes go.mod",
			pushes: []ciRun{main("go1.26.1", "mod", "sum", "1"), main("go1.26.1", "mod", "sum", "2")},
			pr:     main("go1.26.1", "new mod", "sum", "pull request"),
			want:   1,
		},
		{
			name:   "the pull request changes go.sum",
			pushes: []ciRun{main("go1.26.1", "mod", "sum", "1"), main("go1.26.1", "mod", "sum", "2")},
			pr:     main("go1.26.1", "mod", "new sum", "pull request"),
			want:   1,
		},
		{
			// The plan: first a cache with the same go.mod and go.sum, then
			// any other for the same Go version.
			name:   "main changed go.mod after the pull request began",
			pushes: []ciRun{main("go1.26.1", "mod", "sum", "1"), main("go1.26.1", "mod", "sum", "2"), main("go1.26.1", "new mod", "sum", "3")},
			pr:     pr,
			want:   1,
		},
		{
			name:   "the newest cache is from another Go version",
			pushes: []ciRun{main("go1.26.1", "other mod", "sum", "1"), main("go1.27.0", "mod", "sum", "2")},
			pr:     pr,
			want:   0,
		},
		{
			name:   "every cache is from another Go version",
			pushes: []ciRun{main("go1.26.0", "mod", "sum", "1"), main("go1.27.0", "mod", "sum", "2")},
			pr:     pr,
			want:   -1,
		},
		{
			// go1.26.1 is also how go1.26.10 starts. Something has to stand
			// after the version in restore-keys to tell the two apart.
			name:   "another Go version starts with the same characters",
			pushes: []ciRun{main("go1.26.10", "mod", "sum", "1"), main("go1.26.10", "other mod", "sum", "2")},
			pr:     pr,
			want:   -1,
		},
		{
			name:   "no cache yet",
			pushes: nil,
			pr:     pr,
			want:   -1,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			var saved []string
			if tc.frozen {
				saved = append(saved, frozenName(tc.pr))
			}
			for _, push := range tc.pushes {
				saved = append(saved, cache.savedName(t, push))
			}
			want := ""
			if tc.want >= 0 {
				want = cache.savedName(t, tc.pushes[tc.want])
			}
			if got := cache.loadedName(t, saved, tc.pr); got != want {
				t.Errorf("the run loads %q, want %q\nsaved on main, oldest first:\n  %s", got, want, strings.Join(saved, "\n  "))
			}
		})
	}
}

// Criterion 5: the permissions do not change. The token reads the contents of
// the repo and nothing else. Saving a cache needs no permission of its own,
// because the runner has a separate token for it.
func TestCachePermissionsUnchanged(t *testing.T) {
	t.Parallel()
	wf := loadWorkflow(t)

	if got := len(wf.all("permissions")); got != 1 {
		t.Errorf("found %d permissions keys, want one, for the whole workflow", got)
	}
	permissions := wf.child("permissions")
	value, _ := permissions.get("contents")
	if len(permissions) != 1 || value != "read" {
		t.Errorf("permissions = %q, want only contents: read", []string(permissions))
	}
}

// Criterion 5 and the plan: both steps come from the same pinned version of
// actions/cache, so that what one saves the other can read. That each pin is a
// full commit ID is checked by TestWorkflowSteps.
func TestCacheStepsSharePin(t *testing.T) {
	t.Parallel()
	cache := findCacheSteps(t)

	load, _ := cache.load().get("uses")
	save, _ := cache.save().get("uses")
	loadPin, savePin := strings.TrimPrefix(load, loadAction), strings.TrimPrefix(save, saveAction)
	if loadPin != savePin {
		t.Errorf("the load step is pinned to %s and the save step to %s, want the same commit", loadPin, savePin)
	}
}
