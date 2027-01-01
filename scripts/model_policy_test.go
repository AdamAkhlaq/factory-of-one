// Acceptance tests for issue #28: every agent runs on Opus 5.6 at high effort.
// TestAgentFrontMatter in process_test.go holds the four agent files. The
// tests here hold the written policy and the records of the change.
//
// Like process_test.go, these tests only read files. They show that a fact is
// written down where it should be. Whether the words around it are right is
// for the reviewers.
package scripts_test

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// The section of docs/process.md that records what changed since the brief.
// It is history, so it may name an older model.
const differencesSection = "Differences from the brief"

// The day the developer asked for the change, as the docs here write dates.
// \b is the edge of a word, so this does not match inside "31 January 2027".
var modelChangeDate = regexp.MustCompile(`\b1 January 2027\b`)

// squeeze turns every run of spaces and line breaks into one space, so line
// wrapping cannot hide a phrase.
func squeeze(text string) string {
	return strings.Join(strings.Fields(text), " ")
}

// currentProcess returns docs/process.md without the table of differences:
// the part that says how work is done today.
func currentProcess(t *testing.T) string {
	t.Helper()
	text, sections := splitSections(readRepoFile(t, "docs/process.md"))
	// Go visits the keys of a map in a random order. That is fine here,
	// because the tests only ask whether a phrase is there, not where.
	for heading, body := range sections {
		if heading != differencesSection {
			text += "\n" + body
		}
	}
	return squeeze(text)
}

// Criteria 3 and 4: CLAUDE.md and docs/process.md name the model, its id and
// the effort together, and the rest of the policy is still there.
func TestModelPolicyIsWritten(t *testing.T) {
	t.Parallel()
	// \W+ matches any run of characters that are not letters, digits or "_".
	// Here that is the spaces, brackets and backticks between the words.
	model := regexp.MustCompile(`\bOpus 5\.6\W+claude-opus-5-6\W+at\W+high\W+effort\b`)
	// Both files forbid the switch today, each in its own words.
	noSwitch := regexp.MustCompile(`(?i)\b(do not switch|nobody switches) to another model or a lower effort to save usage\b`)

	claude := squeeze(readRepoFile(t, "CLAUDE.md"))
	process := currentProcess(t)

	for _, file := range []struct{ name, text string }{
		{"CLAUDE.md", claude},
		{"docs/process.md", process},
	} {
		if !model.MatchString(file.text) {
			t.Errorf("%s does not say that agents run on Opus 5.6 (`claude-opus-5-6`) at `high` effort", file.name)
		}
		if !noSwitch.MatchString(file.text) {
			t.Errorf("%s no longer forbids another model or a lower effort to save usage", file.name)
		}
	}

	// Only CLAUDE.md had this sentence when the issue was opened.
	if !regexp.MustCompile(`(?i)\busage is a problem, stop and tell the developer\b`).MatchString(claude) {
		t.Errorf("CLAUDE.md no longer says to stop and tell the developer if usage is a problem")
	}
	// An alias is a short name that stands for a full model id.
	if !strings.Contains(process, "`opus`") {
		t.Errorf("docs/process.md does not give the alias `opus` for a subagent started without an agent file")
	}
}

// Criterion 7: no file that tells an agent how to work still names Fable.
//
// This covers CLAUDE.md, the agent files and docs/process.md. It does not
// search the whole repo, because records of past work keep the model that was
// true when they were written. In these files, the place to say what the model
// used to be is the table of differences.
func TestNoRuleNamesTheOldModel(t *testing.T) {
	t.Parallel()
	texts := map[string]string{
		"CLAUDE.md": readRepoFile(t, "CLAUDE.md"),
		"docs/process.md, outside \"" + differencesSection + "\",": currentProcess(t),
	}
	for _, name := range agentNames {
		path := ".claude/agents/" + name + ".md"
		texts[path] = readRepoFile(t, path)
	}

	// This finds the name "Fable 5.2", the id claude-fable-5-2 and the
	// alias `fable`.
	old := regexp.MustCompile(`(?i)\bfable\b`)
	for name, text := range texts {
		if old.MatchString(text) {
			t.Errorf("%s still names Fable, want only Opus 5.6", name)
		}
	}
}

// Criterion 5: one row in the table of differences in docs/process.md records
// the change, with its date and who made it.
func TestProcessDocRecordsModelChange(t *testing.T) {
	t.Parallel()
	_, sections := splitSections(readRepoFile(t, "docs/process.md"))
	for _, line := range strings.Split(sections[differencesSection], "\n") {
		if strings.HasPrefix(line, "|") &&
			strings.Contains(line, "Opus 5.6") &&
			modelChangeDate.MatchString(line) &&
			strings.Contains(line, "developer") {
			return // found it, so the test passes
		}
	}
	t.Errorf("no table row under \"## %s\" in docs/process.md holds \"Opus 5.6\", \"1 January 2027\" and \"developer\"", differencesSection)
}

// Criterion 6: a decision record says what changed, when, who decided, and
// that the developer gave no reason. The index of records links to it.
//
// The issue does not fix the number or the title, so the record is found by
// the two models it has to name.
func TestModelChangeHasDecisionRecord(t *testing.T) {
	t.Parallel()
	entries, err := os.ReadDir(filepath.Join(repoRoot(t), "docs", "decisions"))
	if err != nil {
		t.Fatal(err)
	}
	recordName := regexp.MustCompile(`^\d{4}-.+\.md$`) // not README.md
	var name, text string
	for _, entry := range entries { // sorted by name, so the oldest is first
		if !recordName.MatchString(entry.Name()) {
			continue
		}
		body := squeeze(readRepoFile(t, "docs/decisions/"+entry.Name()))
		if strings.Contains(body, "Fable 5.2") && strings.Contains(body, "Opus 5.6") {
			name, text = entry.Name(), body
			break
		}
	}
	if name == "" {
		t.Fatalf("no record in docs/decisions names both Fable 5.2 and Opus 5.6")
	}

	// The wording is free, so the last pattern takes a "no" word close to
	// "reason" or "why", in either order: "gave no reason", "did not say
	// why", "the reason is not known". .{0,60} is at most 60 characters.
	for _, want := range []struct {
		fact    string
		pattern *regexp.Regexp
	}{
		{"the date, 1 January 2027", modelChangeDate},
		{"who decided: the developer", regexp.MustCompile(`(?i)\bdeveloper\b`)},
		{"that the developer gave no reason", regexp.MustCompile(
			`(?i)\b(no|not|never|without)\b.{0,60}\b(reasons?|why)\b|\b(reasons?|why)\b.{0,60}\b(no|not|never|unknown)\b`)},
	} {
		if !want.pattern.MatchString(text) {
			t.Errorf("docs/decisions/%s does not say %s (looked for %s)", name, want.fact, want.pattern)
		}
	}

	if !strings.Contains(readRepoFile(t, "docs/decisions/README.md"), "]("+name+")") {
		t.Errorf("docs/decisions/README.md has no link to %s", name)
	}
}

// Criterion 8: the changelog has an entry that names the change.
func TestChangelogNamesModelChange(t *testing.T) {
	t.Parallel()
	for _, line := range strings.Split(readRepoFile(t, "CHANGELOG.md"), "\n") {
		if strings.HasPrefix(line, "- ") && strings.Contains(line, "Opus 5.6") {
			return
		}
	}
	t.Errorf("CHANGELOG.md has no entry that names Opus 5.6")
}
