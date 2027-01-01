// Acceptance tests for issue #10, criteria 6 and 16: the risk rules in
// docs/process.md are held by a copy in this file, and the docs say what
// `make check` now covers.
//
// Like process_test.go, these tests only read files.
package scripts_test

import (
	"regexp"
	"slices"
	"strings"
	"testing"
)

// The two lists under "Risk rules" in docs/process.md, in the order they are
// written there. A change to these paths is high risk whatever else it
// touches.
//
// Changing the risk rules means changing these lists in the same pull
// request. That change to a test is itself high risk, and a reviewer sees it.
var protectedPaths = []string{
	".github/**",
	".claude/**",
	"CLAUDE.md",
	"**/CLAUDE.md",
	"**/CLAUDE.local.md",
	"**/AGENTS.md",
	"**/.claude/**",
	"templates/**",
	"Makefile",
	"scripts/**",
	"go.mod",
	"go.sum",
	"facto.yaml",
	"internal/risk/**",
	"internal/gate/**",
	"docs/kickoff.md",
	"docs/process.md",
	"docs/releasing.md",
	"LICENSE",
	"SECURITY.md",
	"CODEOWNERS",
}

// A change that stays inside these paths, and touches no protected path, can
// be low risk.
var lowRiskPaths = []string{
	"cmd/**",
	"internal/**",
	"docs/**",
	"testdata/**",
	"README.md",
	"CHANGELOG.md",
}

// Criterion 6: the list of protected paths and the list of low-risk paths in
// docs/process.md match the copies above, item for item and in order.
//
// Each list is one bullet under "## Risk rules". The paths are the pieces of
// the bullet between backticks.
func TestRiskRulesAreHeld(t *testing.T) {
	t.Parallel()
	_, sections := splitSections(readRepoFile(t, "docs/process.md"))
	rules, ok := sections["Risk rules"]
	if !ok {
		t.Fatalf("docs/process.md has no heading \"## Risk rules\"")
	}

	inBackticks := regexp.MustCompile("`([^`]+)`")
	lists := []struct {
		name   string
		marker string // words that only the bullet with this list holds
		want   []string
	}{
		{"protected paths", "protected path", protectedPaths},
		{"low-risk paths", "low-risk paths", lowRiskPaths},
	}
	for _, list := range lists {
		var bullets []string
		for _, line := range strings.Split(rules, "\n") {
			if strings.HasPrefix(line, "- ") && strings.Contains(line, list.marker) {
				bullets = append(bullets, line)
			}
		}
		if len(bullets) != 1 {
			t.Errorf("found %d bullets under \"## Risk rules\" that hold %q, want exactly one, with the list of %s", len(bullets), list.marker, list.name)
			continue
		}
		var got []string
		// FindAllStringSubmatch returns, for every match, the whole match
		// and then each bracketed part. m[1] is the text between backticks.
		for _, m := range inBackticks.FindAllStringSubmatch(bullets[0], -1) {
			got = append(got, m[1])
		}
		if !slices.Equal(got, list.want) {
			t.Errorf("the %s in docs/process.md are\n  %q\nand the copy in this test is\n  %q\nChanging the risk rules is high risk. If the change is meant, change the copy in the same pull request", list.name, got, list.want)
		}
	}
}

// Criterion 16: docs/process.md, the README and the changelog say what is
// now checked.
//
// The wording is not fixed, so a test can prove little here. It checks three
// things that the docs can hardly avoid. Whether the docs list the rules, and
// list them correctly, is for a reviewer to judge.
func TestDocsSayWhatIsChecked(t *testing.T) {
	t.Parallel()
	// (?i) ignores upper and lower case. \b is the edge of a word, so
	// "rules" does not match inside "ruleset".
	rule := regexp.MustCompile(`(?i)\brules?\b`)
	check := regexp.MustCompile(`(?i)\bchecks?\b|\bchecked\b|\brepocheck\b`)

	// docs/process.md said this while nothing enforced the rules. Once the
	// checks exist, the sentence is no longer true.
	stale := "Checks that enforce these rules are planned, not built"
	if strings.Contains(readRootFile(t, "docs/process.md"), stale) {
		t.Errorf("docs/process.md still says %q, want it to say what make check covers now", stale)
	}

	// The README describes `make check` without the word "rule" today.
	if !rule.MatchString(readRootFile(t, "README.md")) {
		t.Errorf("README.md does not mention the rules that make check now enforces")
	}

	// The changelog has one bullet for each change. No bullet there today
	// speaks of both a rule and a check.
	found := false
	for _, line := range strings.Split(readRepoFile(t, "CHANGELOG.md"), "\n") {
		if strings.HasPrefix(line, "- ") && rule.MatchString(line) && check.MatchString(line) {
			found = true
		}
	}
	if !found {
		t.Errorf("CHANGELOG.md has no entry that says make check now enforces the rules")
	}
}
