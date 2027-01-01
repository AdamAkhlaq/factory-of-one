// Command repocheck enforces the rules for every pull request that a script
// can test. `make check` runs it as the step named "rules".
//
// It judges only the files that git tracks, and it reads four facts about the
// pull request from environment variables: PR_TITLE, PR_BODY, PR_BRANCH and
// PR_AUTHOR. Outside a pull request those are empty, and the rules that need
// them are skipped.
//
// Exit codes: 0 when every rule passes, 1 when a rule fails, and 2 when the
// program itself cannot run, for example outside a git repository.
package main

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"net/url"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"strings"
)

// The names of the rules, as they appear at the start of a failure line.
const (
	ruleLinks       = "links"
	ruleTodo        = "todo"
	ruleBinary      = "binary"
	ruleTopLevel    = "top-level"
	ruleAgentFiles  = "agent-files"
	ruleSessionLink = "session-link"
	ruleTitle       = "title"
	ruleBranch      = "branch"
	ruleIssueLink   = "issue-link"
)

// Two rules look for a piece of text in every tracked file, and this file is
// tracked too. Writing each text in two parts keeps this file from breaking
// the rules it enforces.
const (
	todoWord    = "TO" + "DO"
	sessionText = "claude.ai/code/" + "session_"
)

// binarySniff is how many bytes of a file are read to decide whether it is
// text. Git uses the same number for the same question.
const binarySniff = 8000

// types are the Conventional Commits types allowed in a title and in a
// branch name.
const types = `feat|fix|docs|chore|test|refactor|ci|build|perf|revert`

// regexp.MustCompile turns a pattern into a matcher once, when the program
// starts. It panics on a bad pattern, which is what we want for a pattern
// that is written into the source.
var (
	// A title looks like "feat(scope)!: summary". The scope and the "!" are
	// optional, and the summary must start with a real character.
	titlePattern = regexp.MustCompile(`^(` + types + `)(\([^()]+\))?!?: \S`)

	// A branch looks like "feat/12-short-name".
	branchPattern = regexp.MustCompile(`^(` + types + `)/[0-9]+-[a-z0-9][a-z0-9-]*$`)

	// (?i) makes the match ignore letter case.
	closesPattern = regexp.MustCompile(`(?i)\bcloses #[0-9]+`)

	// \b is a word boundary, so a longer word that merely contains the
	// letters does not count.
	todoPattern  = regexp.MustCompile(`\b` + todoWord + `\b`)
	issuePattern = regexp.MustCompile(`#[0-9]+`)

	// A target that starts with a scheme, such as https: or mailto:, points
	// outside the repo and is not checked.
	schemePattern = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9+.-]*:`)
)

// topLevel is the fixed list of names allowed at the top of the repo: what
// exists today, plus what the planned layout adds.
var topLevel = map[string]bool{
	".claude": true, ".editorconfig": true, ".github": true, ".gitignore": true,
	"CHANGELOG.md": true, "CLAUDE.md": true, "CODEOWNERS": true,
	"CONTRIBUTING.md": true, "LICENSE": true, "Makefile": true,
	"README.md": true, "SECURITY.md": true, "cmd": true, "docs": true,
	"go.mod": true, "go.sum": true, "internal": true, "scripts": true,
	"templates": true, "testdata": true, "facto.yaml": true,
}

func main() {
	os.Exit(run(os.Stdout, os.Stderr))
}

// report collects what the rules found. Each failure and each skipped rule
// is printed as one line, as soon as it is found.
type report struct {
	out      io.Writer
	failures int
}

// fail prints one failure. where is "path" or "path:line", or empty for a
// rule about the pull request.
func (r *report) fail(rule, where, message string) {
	r.failures++
	if where == "" {
		fmt.Fprintf(r.out, "%s: %s\n", rule, message)
		return
	}
	fmt.Fprintf(r.out, "%s: %s: %s\n", rule, where, message)
}

func (r *report) skip(rule, reason string) {
	fmt.Fprintf(r.out, "skipped: %s: %s\n", rule, reason)
}

// run does the work and returns the exit code. Keeping it apart from main
// means every path ends in one os.Exit call.
func run(stdout, stderr io.Writer) int {
	root, err := git("rev-parse", "--show-toplevel")
	if err != nil {
		fmt.Fprintln(stderr, "repocheck: not inside a git repository")
		return 2
	}
	root = strings.TrimSpace(root)

	// -z separates the names with a zero byte, so a name with a space or a
	// newline in it is still read as one name.
	listed, err := git("-C", root, "ls-files", "-z")
	if err != nil {
		fmt.Fprintln(stderr, "repocheck: could not list the tracked files:", err)
		return 2
	}

	rep := &report{out: stdout}
	checkFiles(rep, root, strings.Split(strings.TrimRight(listed, "\x00"), "\x00"))
	checkPullRequest(rep, root)

	if rep.failures > 0 {
		return 1
	}
	return 0
}

// git runs one git command and returns what it printed.
func git(args ...string) (string, error) {
	out, err := exec.Command("git", args...).Output()
	return string(out), err
}

// checkFiles applies the rules about the files in the repo.
func checkFiles(rep *report, root string, files []string) {
	// seenTop remembers the top-level names already reported, so a stray
	// directory with many files gives one failure, not one per file.
	seenTop := map[string]bool{}

	for _, file := range files {
		if file == "" {
			continue
		}

		// strings.Cut splits at the first "/". top is the first part.
		top, _, _ := strings.Cut(file, "/")
		if !topLevel[top] && !seenTop[top] {
			seenTop[top] = true
			rep.fail(ruleTopLevel, top, "not on the list of top-level names in scripts/repocheck")
		}

		// This looks at the path alone, and comes before the file is read. So
		// it also sees links, binary files and files deleted from the disk.
		if instructsAgents(file) {
			rep.fail(ruleAgentFiles, file, "agents take instructions from this file; they are allowed only in the top-level CLAUDE.md and .claude, where the developer sees every change")
		}

		// filepath.FromSlash turns git's "/" into the separator of the
		// system the program runs on.
		data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(file)))
		if err != nil {
			// A tracked file that is deleted in the working tree, or a
			// directory entry such as a submodule. There is nothing to read.
			continue
		}

		if isBinary(data) {
			if !underTestdata(file) {
				rep.fail(ruleBinary, file, "not a text file; binaries are allowed only under testdata")
			}
			continue
		}

		checkText(rep, root, file, data)
	}
}

// instructsAgents reports whether Claude Code would read a file as
// instructions, anywhere but in the two places this repo keeps them: the
// top-level CLAUDE.md and the top-level .claude folder.
//
// strings.EqualFold compares without regard to letter case, because some
// systems treat claude.md and CLAUDE.md as one file. The two allowed places
// are compared exactly.
func instructsAgents(file string) bool {
	if file == "CLAUDE.md" || strings.HasPrefix(file, ".claude/") {
		return false
	}
	for _, name := range []string{"CLAUDE.md", "CLAUDE.local.md", "AGENTS.md"} {
		if strings.EqualFold(path.Base(file), name) {
			return true
		}
	}
	// A whole part of the path has to match, so .claude-notes is fine. The
	// last part counts too: git stores a link to a folder as a file.
	for _, part := range strings.Split(file, "/") {
		if strings.EqualFold(part, ".claude") {
			return true
		}
	}
	return false
}

// isBinary reports whether the start of a file holds a zero byte. Text files
// do not have one.
func isBinary(data []byte) bool {
	if len(data) > binarySniff {
		data = data[:binarySniff]
	}
	return bytes.IndexByte(data, 0) >= 0
}

// underTestdata reports whether one whole part of the path is "testdata".
func underTestdata(file string) bool {
	for _, part := range strings.Split(file, "/") {
		if part == "testdata" {
			return true
		}
	}
	return false
}

// checkText applies the rules that read a text file line by line.
func checkText(rep *report, root, file string, data []byte) {
	markdown := strings.EqualFold(path.Ext(file), ".md")

	// inFence is true while we are inside a fenced code block, and open
	// describes the line that opened it.
	inFence := false
	var open fence

	// A bufio.Scanner reads one line at a time. Its buffer is raised so a
	// very long line does not stop it.
	scanner := bufio.NewScanner(bytes.NewReader(data))
	scanner.Buffer(make([]byte, 0, 64*1024), len(data)+1)

	for number := 1; scanner.Scan(); number++ {
		line := scanner.Text()
		where := fmt.Sprintf("%s:%d", file, number)

		if strings.Contains(line, sessionText) {
			rep.fail(ruleSessionLink, where, "holds a link to a Claude session")
		}

		if !markdown {
			if todoPattern.MatchString(line) && !issuePattern.MatchString(line) {
				rep.fail(ruleTodo, where, "a to-do note needs an issue number, such as #12")
			}
			continue
		}

		// From here on the file is Markdown, and only links are checked.
		trimmed := strings.TrimSpace(line)
		if inFence {
			if open.closedBy(trimmed) {
				inFence = false
			}
			continue
		}
		if f, ok := opensFence(trimmed); ok {
			inFence, open = true, f
			continue
		}

		for _, target := range linkTargets(stripInlineCode(line)) {
			if reason := brokenLink(root, file, target); reason != "" {
				rep.fail(ruleLinks, where, fmt.Sprintf("link to %q: %s", target, reason))
			}
		}
	}
}

// fence describes the line that opens a fenced code block: the character it
// is made of, a backtick or a tilde, and how many there are.
type fence struct {
	char   byte
	length int
}

// opensFence reports whether a line opens a fenced code block. A fence is
// three or more backticks or tildes at the start of the line. A backtick
// fence may not have another backtick later on the line. That is what tells
// it apart from inline code that happens to start a line.
func opensFence(trimmed string) (fence, bool) {
	if trimmed == "" || (trimmed[0] != '`' && trimmed[0] != '~') {
		return fence{}, false
	}
	char := trimmed[0]
	length := leadingRun(trimmed, char)
	if length < 3 {
		return fence{}, false
	}
	if char == '`' && strings.IndexByte(trimmed[length:], '`') >= 0 {
		return fence{}, false
	}
	return fence{char: char, length: length}, true
}

// closedBy reports whether a line closes the fence: the same character, at
// least as many of them, and nothing else on the line. So a block opened with
// four backticks can hold a line of three.
func (f fence) closedBy(trimmed string) bool {
	length := leadingRun(trimmed, f.char)
	return length >= f.length && strings.TrimSpace(trimmed[length:]) == ""
}

// leadingRun counts how many times char is repeated at the start of s.
func leadingRun(s string, char byte) int {
	n := 0
	for n < len(s) && s[n] == char {
		n++
	}
	return n
}

// stripInlineCode removes inline code from a line. Inline code starts with a
// run of backticks and ends at the next run of the same length, so code
// written with two backticks may hold a single one.
func stripInlineCode(line string) string {
	var out strings.Builder
	for i := 0; i < len(line); {
		if line[i] != '`' {
			out.WriteByte(line[i])
			i++
			continue
		}
		run := leadingRun(line[i:], '`')
		end := closingRun(line, i+run, run)
		if end < 0 {
			// No matching run, so these backticks are plain text.
			out.WriteString(line[i : i+run])
			i += run
			continue
		}
		i = end
	}
	return out.String()
}

// closingRun looks, from position from, for a run of exactly length
// backticks. It returns the position just after that run, or -1.
func closingRun(line string, from, length int) int {
	for i := from; i < len(line); {
		if line[i] != '`' {
			i++
			continue
		}
		run := leadingRun(line[i:], '`')
		if run == length {
			return i + run
		}
		i += run
	}
	return -1
}

// linkTargets returns the target of every inline link and image on a line.
// A target follows "](", as in [text](target) and ![alt](target). Looking
// for that pair, and not for a whole link, also finds the outer target when
// one link is wrapped around an image, and when the text holds brackets.
func linkTargets(line string) []string {
	var targets []string
	for i := 0; ; {
		at := strings.Index(line[i:], "](")
		if at < 0 {
			return targets
		}
		i += at + len("](")
		rest := strings.TrimLeft(line[i:], " \t")

		var target string
		if strings.HasPrefix(rest, "<") {
			// A target in angle brackets may hold spaces: [t](<my file.md>).
			end := strings.IndexByte(rest, '>')
			if end < 0 {
				continue
			}
			target = rest[1:end]
		} else {
			// Otherwise the target ends at the first space or bracket. A
			// title in quotes may follow the space, and is not part of it.
			end := strings.IndexAny(rest, " \t)")
			if end < 0 {
				end = len(rest)
			}
			target = rest[:end]
		}
		if target != "" {
			targets = append(targets, target)
		}
	}
}

// brokenLink says what is wrong with a link target, or returns "" when the
// target is fine or is not a file in the repo at all.
func brokenLink(root, file, target string) string {
	// A scheme (https:, mailto:), a bare anchor or a "//host" address points
	// somewhere other than a file in the repo.
	if schemePattern.MatchString(target) || strings.HasPrefix(target, "#") || strings.HasPrefix(target, "//") {
		return ""
	}

	// Drop "#anchor" and "?query". Only the file is checked.
	if i := strings.IndexAny(target, "#?"); i >= 0 {
		target = target[:i]
	}
	// A link may write a space as %20. Turn such codes back into characters.
	if decoded, err := url.PathUnescape(target); err == nil {
		target = decoded
	}
	if target == "" {
		return ""
	}

	var resolved string
	if strings.HasPrefix(target, "/") {
		// A leading "/" means "from the top of the repo".
		resolved = path.Clean(strings.TrimPrefix(target, "/"))
	} else {
		resolved = path.Join(path.Dir(file), target)
	}
	if resolved == ".." || strings.HasPrefix(resolved, "../") {
		return "it points outside the repo"
	}

	if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(resolved))); err != nil {
		// %q prints the path in quotes and escapes a line break, so a path
		// that holds one cannot turn one failure line into two.
		return fmt.Sprintf("%q does not exist", resolved)
	}
	return ""
}

// checkPullRequest applies the rules about the pull request itself.
func checkPullRequest(rep *report, root string) {
	title := os.Getenv("PR_TITLE")
	body := os.Getenv("PR_BODY")
	dependabot := os.Getenv("PR_AUTHOR") == "dependabot[bot]"

	// In CI on a push to main the variables are set but empty, so empty
	// counts the same as not set.
	if title == "" {
		rep.skip(ruleTitle, "no pull request title is known here")
	} else if !titlePattern.MatchString(title) {
		rep.fail(ruleTitle, "", fmt.Sprintf("%q does not follow Conventional Commits: <type>: <summary>, with a type from %s", title, strings.ReplaceAll(types, "|", ", ")))
	}

	// In a pull request the branch is a fact from GitHub. Without one, it is
	// the branch that is checked out. Only then is main skipped: a pull
	// request from a fork's own main branch still has to follow the rule.
	branch := os.Getenv("PR_BRANCH")
	fromGit := branch == ""
	if fromGit {
		branch = currentBranch(root)
	}
	switch {
	case dependabot:
		rep.skip(ruleBranch, "Dependabot names its own branches")
	case branch == "":
		rep.skip(ruleBranch, "no branch is known here")
	case fromGit && branch == "main":
		rep.skip(ruleBranch, "this is main")
	case !branchPattern.MatchString(branch):
		rep.fail(ruleBranch, "", fmt.Sprintf("%q is not named <type>/<issue>-<short-name>", branch))
	}

	switch {
	case title == "":
		rep.skip(ruleIssueLink, "no pull request description is known here")
	case dependabot:
		rep.skip(ruleIssueLink, "Dependabot pull requests have no issue")
	case !closesPattern.MatchString(body):
		rep.fail(ruleIssueLink, "", "the description does not hold \"Closes #<number>\"")
	}
}

// currentBranch returns the name of the branch that is checked out, or ""
// when there is none, as in CI, where a single commit is checked out.
func currentBranch(root string) string {
	out, err := git("-C", root, "symbolic-ref", "--quiet", "--short", "HEAD")
	if err != nil {
		return ""
	}
	return strings.TrimSpace(out)
}
