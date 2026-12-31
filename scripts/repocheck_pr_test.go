// Acceptance tests for issue #10, criteria 7 to 10 and 13: the rules about
// the pull request. They run the program in scripts/repocheck the way
// repocheck_test.go does. See that file for the helpers and for the form of
// the output.
//
// The facts about a pull request reach the program as four environment
// variables: PR_TITLE, PR_BODY, PR_BRANCH and PR_AUTHOR. In CI the workflow
// sets them. Here each test sets them itself.
package scripts_test

import (
	"fmt"
	"testing"
)

// The types that a title and a branch name may start with, from the plan.
var changeTypes = []string{"feat", "fix", "docs", "chore", "test", "refactor", "ci", "build", "perf", "revert"}

// pullRequest holds the four facts. A test starts from goodPR, which passes
// every rule, and changes the one fact it is about.
type pullRequest struct {
	title, body, branch, author string
}

var goodPR = pullRequest{
	title:  "feat: enforce the pull request rules in make check",
	body:   "Closes #10\n\n## Summary\n\nWhat this changes.\n",
	branch: "feat/10-pr-rule-checks",
	author: "octocat",
}

// env returns the facts as environment variables.
func (pr pullRequest) env() []string {
	return []string{
		"PR_TITLE=" + pr.title,
		"PR_BODY=" + pr.body,
		"PR_BRANCH=" + pr.branch,
		"PR_AUTHOR=" + pr.author,
	}
}

// newPullRequestRepo creates a healthy repository as CI checks one out for a
// pull request: on a commit, with no branch checked out. The program never
// writes to the repository, so parallel subtests can share one.
func newPullRequestRepo(t *testing.T) *repo {
	t.Helper()
	r := newRulesRepo(t, map[string]string{"docs/guide.md": "# Guide\n"})
	r.git("checkout", "--quiet", "--detach")
	return r
}

// Every fact is good, so every rule is applied and passes.
func TestRulesPassOnAGoodPullRequest(t *testing.T) {
	t.Parallel()
	res := newPullRequestRepo(t).rules(goodPR.env()...)
	res.wantFailures(t)
	res.wantNotSkipped(t, ruleTitle, ruleBranch, ruleIssueLink)
}

// Criterion 7, the title rule: the title is "<type>[(<scope>)][!]: <summary>",
// with a type from the fixed list and a summary that is not empty.
func TestRulesTitle(t *testing.T) {
	t.Parallel()
	r := newPullRequestRepo(t)

	good := []string{
		"feat(cli): add the version command",
		"feat!: drop the old flag",
		"feat(cli)!: drop the old flag",
		"docs: a summary with: a colon in it",
		// The titles Dependabot is set up to write, in .github/dependabot.yml.
		"build(deps): bump the go-modules group with 2 updates",
		"ci(deps): bump the github-actions group with 2 updates",
		// A title is data. Nothing in it is special to the program.
		"fix: handle \"quotes\", $HOME, `backticks` and $(commands)",
	}
	for _, changeType := range changeTypes {
		good = append(good, changeType+": change one thing")
	}
	for _, title := range good {
		t.Run("allows "+title, func(t *testing.T) {
			t.Parallel()
			pr := goodPR // a copy, because a struct is copied when it is assigned
			pr.title = title
			r.in(t).rules(pr.env()...).wantFailures(t)
		})
	}

	bad := []struct{ title, why string }{
		{"Add the version command", "no type"},
		{"feature: add the version command", "a type that is not on the list"},
		{"style: tidy the output", "a type that other projects use, but not on the list"},
		{"Feat: add the version command", "the types are in lower case"},
		{"feat add the version command", "no colon"},
		{"feat:add the version command", "no space after the colon"},
		{"feat : add the version command", "a space before the colon"},
		{"feat:", "no summary"},
		{"feat: ", "an empty summary"},
		{"(cli): add the version command", "a scope with no type"},
		{"feat(cli: add the version command", "the scope is not closed"},
		{"feat!(cli): drop the old flag", "the ! comes after the scope, not before it"},
	}
	for _, tc := range bad {
		t.Run("refuses "+tc.title, func(t *testing.T) {
			t.Parallel()
			pr := goodPR
			pr.title = tc.title
			r.in(t).rules(pr.env()...).wantFailures(t, failure{rule: ruleTitle, why: tc.why})
		})
	}
}

// Criterion 8, the branch rule: the branch is "<type>/<issue>-<short-name>",
// with a type from the same list, an issue number of digits, and a short name
// of lower-case letters, digits and hyphens. Here the name comes from
// PR_BRANCH, as it does in CI.
func TestRulesBranchFromPullRequest(t *testing.T) {
	t.Parallel()
	r := newPullRequestRepo(t)

	good := []string{
		"feat/10-pr-rule-checks",
		"fix/3-a",
		"docs/12-roadmap",
		"chore/7-go-1-27",
	}
	for _, changeType := range changeTypes {
		good = append(good, changeType+"/1-one-thing")
	}
	for _, branch := range good {
		t.Run("allows "+branch, func(t *testing.T) {
			t.Parallel()
			pr := goodPR
			pr.branch = branch
			r.in(t).rules(pr.env()...).wantFailures(t)
		})
	}

	bad := []struct{ branch, why string }{
		{"wip", "no type and no issue"},
		// The second amendment: when PR_BRANCH is set the rule always
		// applies. A pull request from a fork's own main branch gets no pass.
		{"main", "a pull request from a branch named main"},
		{"feat/pr-rule-checks", "no issue number"},
		{"feat/10", "no short name"},
		{"feat/10-", "an empty short name"},
		{"feat/rule-checks-10", "the issue number comes first"},
		{"feat/10-PR-rule-checks", "capital letters in the short name"},
		{"feat/10_pr_rule_checks", "underscores"},
		{"feat/10-pr/rule-checks", "a second slash"},
		{"feature/10-pr-rule-checks", "a type that is not on the list"},
		{"feat-10-pr-rule-checks", "no slash after the type"},
		{"claude/pr-rule-checks-AbC12", "a branch named by a tool"},
		// Criterion 10: the name does not make a pull request Dependabot's.
		{"dependabot/go_modules/go-modules-1a2b3c4d5e", "Dependabot's kind of name, but not Dependabot's pull request"},
	}
	for _, tc := range bad {
		t.Run("refuses "+tc.branch, func(t *testing.T) {
			t.Parallel()
			pr := goodPR
			pr.branch = tc.branch
			r.in(t).rules(pr.env()...).wantFailures(t, failure{rule: ruleBranch, why: tc.why})
		})
	}
}

// Criterion 8, run locally: with no PR_BRANCH the branch is the one that git
// has checked out. The rule is skipped on main and when no branch is known.
// PR_BRANCH comes first when both are there.
//
// No test here sets PR_TITLE, so the title and issue-link rules are skipped.
func TestRulesBranchFromGit(t *testing.T) {
	t.Parallel()
	files := map[string]string{"docs/guide.md": "# Guide\n"}

	t.Run("a good branch passes", func(t *testing.T) {
		t.Parallel()
		r := newRulesRepo(t, files)
		r.git("checkout", "--quiet", "-b", "feat/10-pr-rule-checks")
		res := r.rules()
		res.wantFailures(t)
		res.wantNotSkipped(t, ruleBranch)
	})

	t.Run("a bad branch fails", func(t *testing.T) {
		t.Parallel()
		r := newRulesRepo(t, files)
		r.git("checkout", "--quiet", "-b", "wip")
		r.rules().wantFailures(t, failure{rule: ruleBranch, why: "the branch that is checked out is wip"})
	})

	t.Run("skipped on main", func(t *testing.T) {
		t.Parallel()
		res := newRulesRepo(t, files).rules()
		res.wantFailures(t)
		res.wantSkipped(t, ruleBranch)
	})

	t.Run("skipped when no branch is checked out", func(t *testing.T) {
		t.Parallel()
		r := newRulesRepo(t, files)
		r.git("checkout", "--quiet", "--detach")
		res := r.rules()
		res.wantFailures(t)
		res.wantSkipped(t, ruleBranch)
	})

	t.Run("PR_BRANCH is used, not the good branch in git", func(t *testing.T) {
		t.Parallel()
		r := newRulesRepo(t, files)
		r.git("checkout", "--quiet", "-b", "feat/10-pr-rule-checks")
		r.rules("PR_BRANCH=wip").wantFailures(t, failure{rule: ruleBranch, why: "PR_BRANCH is wip"})
	})

	t.Run("PR_BRANCH is used, not the bad branch in git", func(t *testing.T) {
		t.Parallel()
		r := newRulesRepo(t, files)
		r.git("checkout", "--quiet", "-b", "wip")
		r.rules("PR_BRANCH=feat/10-pr-rule-checks").wantFailures(t)
	})
}

// Criterion 9, the issue-link rule: the description holds "Closes #<number>",
// in any letter case.
func TestRulesIssueLink(t *testing.T) {
	t.Parallel()
	r := newPullRequestRepo(t)

	good := []struct{ name, body string }{
		{"alone", "Closes #10"},
		{"in lower case", "closes #10"},
		{"in capitals", "CLOSES #10"},
		{"with a full stop", "Closes #10."},
		{"below other text", "## Summary\n\nWhat this changes.\n\nCloses #10\n\n## Why\n\nThe reason.\n"},
		{"in a sentence", "This closes #10 and tidies the docs."},
	}
	for _, tc := range good {
		t.Run("allows the link "+tc.name, func(t *testing.T) {
			t.Parallel()
			pr := goodPR
			pr.body = tc.body
			r.in(t).rules(pr.env()...).wantFailures(t)
		})
	}

	bad := []struct{ name, body string }{
		{"an empty description", ""},
		{"no link at all", "## Summary\n\nWhat this changes.\n"},
		// The first line of .github/pull_request_template.md, left as it is.
		{"the template, not filled in", "Closes #\n\n## Summary\n\nWhat this changes.\n"},
		{"a number without a #", "Closes 10"},
		{"a # without a number", "Closes #abc"},
		{"only the number", "#10"},
		{"another word", "Fixes #10"},
		{"the word cut short", "Close #10"},
	}
	for _, tc := range bad {
		t.Run("refuses "+tc.name, func(t *testing.T) {
			t.Parallel()
			pr := goodPR
			pr.body = tc.body
			r.in(t).rules(pr.env()...).wantFailures(t, failure{rule: ruleIssueLink, why: tc.name})
		})
	}
}

// Criterion 10: a pull request opened by Dependabot is exempt from the branch
// and issue-link rules, and still has to pass the title rule. The exemption
// depends on who opened the pull request. That is PR_AUTHOR, and it must be
// exactly "dependabot[bot]".
func TestRulesDependabot(t *testing.T) {
	t.Parallel()
	r := newPullRequestRepo(t)

	// What a pull request from Dependabot looks like: its own kind of branch
	// name, and a description with no issue in it.
	dependabot := pullRequest{
		title:  "ci(deps): bump the github-actions group with 2 updates",
		body:   "Bumps the github-actions group with 2 updates.\n",
		branch: "dependabot/github_actions/github-actions-1a2b3c4d5e",
		author: "dependabot[bot]",
	}

	t.Run("exempt from the branch and issue-link rules", func(t *testing.T) {
		t.Parallel()
		res := r.in(t).rules(dependabot.env()...)
		res.wantFailures(t)
		res.wantSkipped(t, ruleBranch, ruleIssueLink)
		res.wantNotSkipped(t, ruleTitle)
	})

	t.Run("the title rule still applies", func(t *testing.T) {
		t.Parallel()
		pr := dependabot
		pr.title = "Bump the github-actions group with 2 updates"
		r.in(t).rules(pr.env()...).wantFailures(t, failure{rule: ruleTitle, why: "Dependabot is not exempt from the title rule"})
	})

	// The same pull request from anyone else breaks both rules.
	others := []struct{ author, why string }{
		{"octocat", "another account, whatever the branch is called"},
		{"dependabot", "not the whole name"},
		{"Dependabot[bot]", "not the same letter case"},
		{"not-dependabot[bot]", "the name only ends that way"},
		{"dependabot[bot]-fan", "the name only starts that way"},
		{"", "no author is known"},
	}
	for _, tc := range others {
		t.Run(fmt.Sprintf("no exemption for the author %q", tc.author), func(t *testing.T) {
			t.Parallel()
			pr := dependabot
			pr.author = tc.author
			res := r.in(t).rules(pr.env()...)
			res.wantFailures(t,
				failure{rule: ruleBranch, why: tc.why},
				failure{rule: ruleIssueLink, why: tc.why},
			)
			res.wantNotSkipped(t, ruleBranch, ruleIssueLink)
		})
	}
}

// The plan and the amendment: when PR_TITLE is not set, the title and
// issue-link rules are skipped, and the output says so. That is the case on a
// developer's machine.
func TestRulesSkippedWithoutAPullRequest(t *testing.T) {
	t.Parallel()

	t.Run("no facts are set", func(t *testing.T) {
		t.Parallel()
		// The repository is on main, so the branch rule is skipped as well.
		res := newRulesRepo(t, map[string]string{"docs/guide.md": "# Guide\n"}).rules()
		res.wantFailures(t)
		res.wantSkipped(t, ruleTitle, ruleIssueLink, ruleBranch)
	})

	// The workflow also runs on a push to main. That event holds no pull
	// request, so each expression under "env" comes out empty, and the
	// variables are set to nothing. A step cannot leave a variable out for
	// one event only. So an empty variable has to count as "not set", or
	// every push to main would fail the title rule. The same goes for an
	// empty PR_BRANCH: the branch is then the one git has checked out.
	t.Run("the facts are set but empty, as on a push to main", func(t *testing.T) {
		t.Parallel()
		res := newRulesRepo(t, map[string]string{"docs/guide.md": "# Guide\n"}).rules(pullRequest{}.env()...)
		res.wantFailures(t)
		res.wantSkipped(t, ruleTitle, ruleIssueLink, ruleBranch)
	})

	// With a title there is a pull request, and an empty description is then
	// a description with no issue link.
	t.Run("a title with an empty description is not skipped", func(t *testing.T) {
		t.Parallel()
		pr := goodPR
		pr.body = ""
		res := newPullRequestRepo(t).rules(pr.env()...)
		res.wantFailures(t, failure{rule: ruleIssueLink, why: "the description is empty"})
		res.wantNotSkipped(t, ruleTitle, ruleIssueLink)
	})
}

// Criterion 13 and the amendment: every failure is printed, not only the
// first, and each one names its rule and, where there is one, the file and
// the line. This repository breaks all eight rules at once.
func TestRulesPrintEveryFailure(t *testing.T) {
	t.Parallel()
	r := newRulesRepo(t, map[string]string{
		"docs/guide.md":           "# Guide\n\n[missing](missing.md)\n",
		"internal/thing/thing.go": "package thing\n\n// " + todoWord + ": tidy this up\n",
		"docs/img/logo.png":       "\x89PNG\x00",
		"notes.txt":               "Some notes.\n",
		"docs/run.txt":            "https://" + sessionText + "01ExampleOnly\n",
	})
	pr := pullRequest{
		title:  "Add the version command",
		body:   "What this changes.\n",
		branch: "wip",
		author: "octocat",
	}
	r.rules(pr.env()...).wantFailures(t,
		failure{rule: ruleLinks, path: "docs/guide.md", line: 3},
		failure{rule: ruleTodo, path: "internal/thing/thing.go", line: 3},
		failure{rule: ruleBinary, path: "docs/img/logo.png"},
		failure{rule: ruleTopLevel, path: "notes.txt"},
		failure{rule: ruleSessionLink, path: "docs/run.txt", line: 1},
		failure{rule: ruleTitle},
		failure{rule: ruleBranch},
		failure{rule: ruleIssueLink},
	)
}
