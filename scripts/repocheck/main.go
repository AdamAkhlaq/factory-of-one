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

	// An inline Markdown link or image: [text](target) or ![text](target).
	// The first group is the target. A title in quotes may follow it.
	linkPattern = regexp.MustCompile(`!?\[[^\]]*\]\(\s*<?([^)\s>]+)>?(?:\s+"[^"]*")?\s*\)`)

	// A target that starts with a scheme, such as https: or mailto:, points
	// outside the repo and is not checked.
	schemePattern = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9+.-]*:`)

	// Inline code is text between backticks. Links inside it are examples.
	inlineCodePattern = regexp.MustCompile("`[^`]*`")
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

	// fence holds the marker of the fenced code block we are inside, or ""
	// when we are outside one.
	fence := ""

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
		if fence != "" {
			if strings.HasPrefix(trimmed, fence) {
				fence = ""
			}
			continue
		}
		if strings.HasPrefix(trimmed, "```") {
			fence = "```"
			continue
		}
		if strings.HasPrefix(trimmed, "~~~") {
			fence = "~~~"
			continue
		}

		prose := inlineCodePattern.ReplaceAllString(line, "")
		for _, match := range linkPattern.FindAllStringSubmatch(prose, -1) {
			target := match[1]
			if broken, resolved := brokenLink(root, file, target); broken {
				rep.fail(ruleLinks, where, fmt.Sprintf("link to %q, but %s does not exist", target, resolved))
			}
		}
	}
}

// brokenLink reports whether a link target points at a file in the repo that
// does not exist. It also returns the path it looked for.
func brokenLink(root, file, target string) (bool, string) {
	if schemePattern.MatchString(target) || strings.HasPrefix(target, "#") {
		return false, ""
	}

	// Drop "#anchor" and "?query". Only the file is checked.
	if i := strings.IndexAny(target, "#?"); i >= 0 {
		target = target[:i]
	}
	if target == "" {
		return false, ""
	}

	var resolved string
	if strings.HasPrefix(target, "/") {
		// A leading "/" means "from the top of the repo".
		resolved = path.Clean(strings.TrimPrefix(target, "/"))
	} else {
		resolved = path.Join(path.Dir(file), target)
	}

	if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(resolved))); err != nil {
		return true, resolved
	}
	return false, resolved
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

	branch := os.Getenv("PR_BRANCH")
	if branch == "" {
		branch = currentBranch(root)
	}
	switch {
	case dependabot:
		rep.skip(ruleBranch, "Dependabot names its own branches")
	case branch == "":
		rep.skip(ruleBranch, "no branch is known here")
	case branch == "main":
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
