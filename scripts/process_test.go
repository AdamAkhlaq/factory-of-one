// Acceptance tests for issue #7: the process files. They cover CLAUDE.md, the
// agent definitions in .claude/agents, the yap skill and docs/process.md, with
// the names fixed by the amendment in the issue comment of 2026-12-31.
//
// Every test here only reads files. A test can show that a file has the right
// shape and names the right things. Whether the words are right is for the
// reviewers: that CLAUDE.md holds only what cannot be a check, that each agent
// file really states its limits, and that each decision is recorded faithfully.
package scripts_test

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// The full source commit of the yap skill, as the amendment gives it. When the
// copy is updated on purpose, this line changes in the same pull request.
const yapSourceCommit = "f7b7c6a29a40d97805dc829ee3ba5c70c23b44fb"

// The SHA-256 of docs/kickoff.md as it was when issue #7 was opened.
const kickoffSHA256 = "9765c5b7beff5553facf375a3592bb978568ab5c0e8ff0ee0493c12e90bdc51b"

// The four agent files, without ".md", in the order os.ReadDir lists them.
var agentNames = []string{"builder", "reviewer-a", "reviewer-b", "test-writer"}

// readRepoFile returns a file exactly as it is on disk. The path is relative
// to the repo root and written with forward slashes. Compare readRootFile in
// repo_test.go, which squeezes the white space and so loses the line breaks.
func readRepoFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(repoRoot(t), filepath.FromSlash(path)))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// sha256Hex returns the SHA-256 of text as 64 lowercase hex characters.
func sha256Hex(text string) string {
	// Sum256 returns an array of 32 bytes. EncodeToString wants a slice, and
	// sum[:] is the slice that covers the whole array.
	sum := sha256.Sum256([]byte(text))
	return hex.EncodeToString(sum[:])
}

// Criterion 1: CLAUDE.md is at the top level, has fewer than 100 lines and
// links to docs/process.md.
func TestClaudeMd(t *testing.T) {
	t.Parallel()
	text := readRepoFile(t, "CLAUDE.md")

	// Every line ends with a line break, except perhaps the last one.
	lines := strings.Count(text, "\n")
	if text != "" && !strings.HasSuffix(text, "\n") {
		lines++
	}
	if lines >= 100 {
		t.Errorf("CLAUDE.md has %d lines, want fewer than 100", lines)
	}

	// A Markdown link is [words](target). This matches the target, with an
	// optional "./" in front and an optional "#section" behind.
	link := regexp.MustCompile(`\]\((\./)?docs/process\.md(#[^)]*)?\)`)
	if !link.MatchString(text) {
		t.Errorf("CLAUDE.md has no Markdown link to docs/process.md")
	}
}

// loadAgent reads .claude/agents/<name>.md. It returns the front matter as
// key -> value, and the body, which is everything below the front matter.
//
// Front matter is the block between two "---" lines at the top of the file,
// with one "key: value" on each line.
func loadAgent(t *testing.T, name string) (fields map[string]string, body string) {
	t.Helper()
	text := readRepoFile(t, ".claude/agents/"+name+".md")

	// CutPrefix removes a prefix. Its last result says whether the prefix
	// was there at all.
	rest, found := strings.CutPrefix(text, "---\n")
	if !found {
		t.Fatalf("%s.md does not start with a --- line", name)
	}
	// Cut splits a string in two at the first separator it finds. Adding
	// "\n" in front lets one search find the closing line both in the usual
	// place and when the front matter is empty.
	block, body, found := strings.Cut("\n"+rest, "\n---\n")
	if !found {
		t.Fatalf("%s.md has no second --- line to close the front matter", name)
	}

	fields = map[string]string{}
	for _, line := range strings.Split(block, "\n") {
		if key, value, ok := strings.Cut(line, ":"); ok {
			fields[key] = strings.TrimSpace(value)
		}
	}
	return fields, body
}

// Criterion 2: .claude/agents has one file for each of the four roles, and no
// other file.
func TestAgentFilesAreTheFourRoles(t *testing.T) {
	t.Parallel()
	entries, err := os.ReadDir(filepath.Join(repoRoot(t), ".claude", "agents"))
	if err != nil {
		t.Fatal(err)
	}
	var got, want []string
	for _, entry := range entries { // os.ReadDir sorts by file name
		got = append(got, entry.Name())
	}
	for _, name := range agentNames {
		want = append(want, name+".md")
	}
	if !slices.Equal(got, want) {
		t.Errorf(".claude/agents holds %v, want exactly %v", got, want)
	}
}

// Criterion 2: every agent file sets the model and the effort. The amendment
// adds the other three lines of the front matter.
func TestAgentFrontMatter(t *testing.T) {
	t.Parallel()
	for _, name := range agentNames {
		fields, _ := loadAgent(t, name)

		// A key that is missing from a map reads as "", so one comparison
		// covers both a missing line and a wrong value.
		for key, want := range map[string]string{
			"name":   name,
			"model":  "claude-fable-5-2",
			"effort": "high",
		} {
			if got := fields[key]; got != want {
				t.Errorf("%s.md: front matter has %s: %q, want %q", name, key, got, want)
			}
		}
		if fields["description"] == "" {
			t.Errorf("%s.md: front matter has no description", name)
		}
		// tools is a comma-separated list, so no item in it may be empty.
		for _, tool := range strings.Split(fields["tools"], ",") {
			if strings.TrimSpace(tool) == "" {
				t.Errorf("%s.md: front matter has tools: %q, want a comma-separated list of tools", name, fields["tools"])
				break
			}
		}
	}
}

// Amendment: the reviewers cannot edit files, so their tools line holds
// neither Edit nor Write. MultiEdit and NotebookEdit change files as well, so
// this test refuses them too.
//
// It cannot stop a reviewer writing a file through a shell command, if the
// tools line allows Bash.
func TestReviewersCannotEdit(t *testing.T) {
	t.Parallel()
	// The brackets on each side stop a match in the middle of a longer name.
	// "[^A-Za-z]" means any character that is not a letter.
	editing := regexp.MustCompile(`(^|[^A-Za-z])(Edit|Write|MultiEdit|NotebookEdit)($|[^A-Za-z])`)
	for _, name := range []string{"reviewer-a", "reviewer-b"} {
		fields, _ := loadAgent(t, name)
		if m := editing.FindStringSubmatch(fields["tools"]); m != nil {
			t.Errorf("%s.md: tools holds %s, want no tool that edits files", name, m[2])
		}
	}
}

// Criterion 2: each agent file states what the role must not do and must not
// read. The wording is not fixed, so this only checks that the body forbids
// something and says something about reading. Whether it forbids the right
// things is for a reviewer to judge.
func TestAgentFilesStateLimits(t *testing.T) {
	t.Parallel()
	// (?i) makes a pattern ignore upper and lower case. \b is the edge of a
	// word, so "read" does not match inside "already" or "thread".
	forbids := regexp.MustCompile(`(?i)\b(must not|must never|do not|don't|never|may not|cannot)\b`)
	reading := regexp.MustCompile(`(?i)\bread(s|ing)?\b`)
	for _, name := range agentNames {
		_, body := loadAgent(t, name)
		if !forbids.MatchString(body) {
			t.Errorf("%s.md: the text below the front matter does not say what the role must not do", name)
		}
		if !reading.MatchString(body) {
			t.Errorf("%s.md: the text below the front matter does not say what the role must not read", name)
		}
	}
}

// Criterion 3: the yap skill is a copy that nobody has edited, and
// docs/process.md records where it came from.
//
// A hermetic test cannot fetch the original, so it proves a little less than
// "byte for byte". docs/process.md records the SHA-256 of the copy, and this
// test fails when the file no longer matches it. To change the skill, an
// agent would have to change the recorded hash too, which a reviewer sees.
func TestYapSkillMatchesRecordedHash(t *testing.T) {
	t.Parallel()
	skill := readRepoFile(t, ".claude/skills/yap/SKILL.md")
	process := readRepoFile(t, "docs/process.md")

	if skill == "" {
		t.Fatalf(".claude/skills/yap/SKILL.md is empty")
	}
	// Every run of exactly 64 lowercase hex characters in docs/process.md.
	recorded := regexp.MustCompile(`\b[0-9a-f]{64}\b`).FindAllString(process, -1)
	if got := sha256Hex(skill); !slices.Contains(recorded, got) {
		t.Errorf("the SHA-256 of .claude/skills/yap/SKILL.md is %s, but docs/process.md records %v", got, recorded)
	}
	if !strings.Contains(process, yapSourceCommit) {
		t.Errorf("docs/process.md does not record the full source commit of the yap skill, %s", yapSourceCommit)
	}
}

// splitSections cuts a Markdown file at its second-level headings. It returns
// the text above the first "## " line, and the text below each such line,
// keyed by the heading. Backticks are dropped from a heading, so "## Intent
// and `yap`" is found under "Intent and yap".
func splitSections(text string) (top string, sections map[string]string) {
	sections = map[string]string{}
	current := "" // the heading we are below; "" until the first one
	inCode := false
	for _, line := range strings.Split(text, "\n") {
		// A line that starts with ``` opens or closes a code block. A "## "
		// line inside one is an example, not a heading.
		if strings.HasPrefix(strings.TrimSpace(line), "```") {
			inCode = !inCode
		}
		if heading, ok := strings.CutPrefix(line, "## "); ok && !inCode {
			current = strings.TrimSpace(strings.ReplaceAll(heading, "`", ""))
			sections[current] = ""
			continue
		}
		if current == "" {
			top += line + "\n"
		} else {
			sections[current] += line + "\n"
		}
	}
	return top, sections
}

// Criterion 4, with the names from the amendment: docs/process.md opens with a
// summary under its title and has a section for each part of the process.
// "Differences from the brief" is the home for criterion 5.
//
// The test shows that each section exists and is not empty. What a section
// says, and whether the summary is short, is for a reviewer to judge.
func TestProcessDocSections(t *testing.T) {
	t.Parallel()
	top, sections := splitSections(readRepoFile(t, "docs/process.md"))

	// strings.Fields would split on every space, so split into lines first
	// and keep the ones that hold text.
	var opening []string
	for _, line := range strings.Split(top, "\n") {
		if strings.TrimSpace(line) != "" {
			opening = append(opening, line)
		}
	}
	switch {
	case len(opening) == 0 || !strings.HasPrefix(opening[0], "# "):
		t.Errorf("docs/process.md does not open with a title, a line that starts with \"# \"")
	case len(opening) < 2 || strings.HasPrefix(opening[1], "#"):
		t.Errorf("docs/process.md has no summary between its title and its first heading")
	}

	for _, want := range []string{
		"Flow",
		"Roles",
		"Review",
		"Risk rules",
		"Merging",
		"Run record",
		"Intent and yap",
		"Repo settings",
		"Differences from the brief",
	} {
		// Reading a map can give two results. The second one says whether
		// the key is there, which the value alone cannot: an empty section
		// and a missing one both read as "".
		body, ok := sections[want]
		if !ok {
			t.Errorf("docs/process.md has no heading \"## %s\"", want)
		} else if strings.TrimSpace(body) == "" {
			t.Errorf("docs/process.md has nothing under \"## %s\"", want)
		}
	}
}

// Criterion 5: docs/process.md records every decision in the issue's list,
// and the decision on size from the plan.
//
// The wording is not fixed, so each decision is looked for by a word or name
// that a record of it can hardly leave out. A match shows that the decision
// is mentioned somewhere in the file. Whether it is recorded correctly, and
// marked where it differs from the brief, is for a reviewer to judge.
//
// The yap decision is not in this list: TestYapSkillMatchesRecordedHash looks
// for the source commit.
func TestProcessDocRecordsDecisions(t *testing.T) {
	t.Parallel()
	// readRootFile squeezes the white space, so a name such as "Spike 2" is
	// found even when a line break falls in the middle of it.
	text := readRootFile(t, "docs/process.md")

	// A table-driven test: a list of cases, and one loop that checks them
	// all. Each case here is a struct with two fields, declared in place.
	decisions := []struct {
		name    string
		mention string // a regular expression
	}{
		{"language: scripts/build-metrics is written in Go", `(?i)\bbuild[- ]metrics\b`},
		{"licence: MIT", `\bMIT\b`},
		{"public numbers: token and cost figures are public", `(?i)\bcosts?\b`},
		{"usage: no limit beyond the gates", `(?i)\busage\b`},
		{"size: both 400-line rules are removed", `\b400\b`},
		{"size: max_changed_lines goes with them", `\bmax_changed_lines\b`},
		{"PR 4 is split into about four pull requests", `(?i)\b(PR|pull request) 4\b`},
		{"layout: no placeholder files", `(?i)\bplaceholders?\b`},
		{"repo settings: a cloud session can only change labels", `(?i)\blabels?\b`},
		{"spike 2 may start one subagent on other settings", `(?i)\bspike 2\b`},
		{"tests first applies where behaviour changes", `(?i)\btests?[- ]first\b`},
		{"gate 1 approvals are given in the session chat", `(?i)\bgate 1\b`},
		{"identity: commits carry a co-author line", `(?i)\bco-?author`},
		{"merging: the instruction to merge PR 1 (#2) covered that PR only", `(?i)\b(PR|pull request) 1\b|#2\b`},
	}
	for _, decision := range decisions {
		if !regexp.MustCompile(decision.mention).MatchString(text) {
			t.Errorf("docs/process.md does not mention the decision %q (looked for %s)", decision.name, decision.mention)
		}
	}
}

// Criterion 5: docs/kickoff.md stays unchanged. The brief is the record of
// where the project started, and docs/process.md holds the differences.
//
// If the brief ever has to change, that is the developer's decision. The
// same pull request then updates kickoffSHA256 at the top of this file.
func TestKickoffUnchanged(t *testing.T) {
	t.Parallel()
	if got := sha256Hex(readRepoFile(t, "docs/kickoff.md")); got != kickoffSHA256 {
		t.Errorf("docs/kickoff.md has changed: its SHA-256 is %s, want %s. Record differences in docs/process.md instead", got, kickoffSHA256)
	}
}
