# Spike 6: how should low-risk pull requests merge without the developer?

**Recommendation: one workflow on `main` that checks every gate itself and then merges one exact commit.** It should not use GitHub's own auto-merge, because that stays switched on when new, unreviewed commits arrive.

**This is a proposal. Nothing in it is built.** The developer approves it, changes it or rejects it. Building it is separate, high-risk work.

Written on 1 January 2027. The question comes from section 17 of the [kickoff brief](../kickoff.md), and the rules from its section 3. Claims about GitHub link to its docs. None of them was tried here, unless the page says so or names another spike.

## What it does

When every line below is true, the workflow merges the pull request. When one is not, it does nothing and says which one.

1. The variable `FACTO_AUTOMERGE` is exactly `on`.
2. The pull request is open, is not a draft, and goes into `main`.
3. Its branch is in this repo, not in a fork, and its author is the developer's account.
4. It has neither the `hold` label nor the `needs-human` label.
5. The risk rules, run from `main`, say **low**.
6. The coordinator's gate 2 comment for this commit says **low**, and neither the pull request nor its issue has the label `risk:high`.
7. The newest `check` on the head commit passed, and it came from a run of `ci.yml` that the pull request started.
8. Both reviewers passed this change, with no open blockers.

```mermaid
flowchart TD
    done["CI finishes, or the coordinator<br/>posts its gate 2 comment"]:::planned --> start["Workflow starts from main"]:::planned
    start --> switch{"FACTO_AUTOMERGE is on?"}:::planned
    switch -- no --> stop["Do nothing"]:::planned
    switch -- yes --> facts["Read facts from GitHub's API:<br/>files, labels, checks, comments, issue"]:::planned
    facts --> rules{"Risk rules from main<br/>say low?"}:::planned
    rules -- no --> human["Wait for the developer"]:::planned
    rules -- yes --> gates{"Checks passed, both<br/>reviews passed, no hold?"}:::planned
    gates -- no --> human
    gates -- yes --> merge["Merge this exact commit"]:::planned
    merge --> after["Start CI on main"]:::planned
    classDef planned stroke-dasharray: 5 5
```

Everything in the diagram is planned.

## The six points in the brief

### 1. The risk rules come from `main`

The workflow checks out `main` and runs the risk rules from there. It gives them a list of changed files, which it reads from GitHub's API. The pull request's own copy of the rules is never used. Changing the rules is high risk, so a pull request cannot loosen them and merge itself.

The risk label on the pull request is for people to read. The workflow ignores a `risk:low` label and works the risk out again. It does obey `risk:high`, on the pull request or on its issue, because a level may be raised.

The coordinator sets both labels at gate 2, as it does today. It also posts a gate 2 comment today, but [the process](../process.md) does not yet say that it must, or in what form. That has to be added first, with the level and the commit on fixed lines.

Two details to get right:

- A file that was renamed has two paths. Both count.
- GitHub [lists 3,000 files at most](https://docs.github.com/en/rest/pulls/pulls#list-pull-requests-files). If the list is shorter than the number of changed files, the risk is high.

### 2. The workflow runs from `main` and never touches the pull request's code

It starts on two events: [`workflow_run`](https://docs.github.com/en/actions/reference/workflows-and-actions/events-that-trigger-workflows#workflow_run), when CI finishes, and [`issue_comment`](https://docs.github.com/en/actions/reference/workflows-and-actions/events-that-trigger-workflows#issue_comment), when the coordinator posts its gate 2 comment. GitHub runs both from the default branch.

It never checks out the pull request, never downloads a file that its CI run made, and uses no cache. Titles, descriptions, branch names and comments are text that an agent or a stranger wrote. They reach the program as data and never as part of a command.

### 3. No `pull_request_target`

It is not needed, because the two events above also run from `main`. They carry the same danger: GitHub warns that [running untrusted code on `workflow_run`](https://docs.github.com/en/actions/reference/workflows-and-actions/events-that-trigger-workflows#workflow_run) can give that code write access. Point 2 is what keeps this safe, not the choice of event.

### 4. Pull requests from forks are left out

The workflow compares the repo of the head branch with this repo and stops if they differ. It also stops if the author is not the developer's account. That leaves out Dependabot too, whose changes touch protected paths anyway.

### 5. The off switch

- **Stop all of them:** set the repo variable `FACTO_AUTOMERGE` to `off`. The brief asks for this. The proposal goes one step further: anything other than `on` counts as off, so a missing or misspelt value stops merging.
- **Stop one:** add the `hold` label.

The merge job reads the labels again right before it merges. It should look at the variable again too, but it is not known whether GitHub gives a run the new value or the one from its start. On 1 January 2027 a session of ours tried to read the repo's variables with `gh api repos/AdamAkhlaq/factory-of-one/actions/variables` and the session's proxy answered 403. Changing one was not tried. An agent **can** remove a `hold` label. For a pull request that must not merge, close it or use the variable.

### 6. What should run after an automated merge

A merge made with the built-in token [does not start other workflows](https://docs.github.com/en/actions/concepts/security/github_token#when-github_token-triggers-workflow-runs), apart from a few named exceptions. So the CI run on `main` that follows every merge today would not happen. That run has two jobs: it shows that `main` is healthy, and it saves the cache that pull requests start from.

One exception is `workflow_dispatch`, which is a request to start a named workflow. The merge workflow uses it to start CI on `main` after each merge. `ci.yml` needs a change to allow it. That start must run on `main` only. Started on a pull request's branch, it would report a `check` that skipped the rules for the title, the branch and the issue link, because there is no pull request to read them from.

The other way is a second login, such as a GitHub App or a personal token. A merge made with one [does start other workflows](https://docs.github.com/en/actions/concepts/security/github_token#when-github_token-triggers-workflow-runs), but its key would have to be stored as a secret. It is not worth that for one workflow. Releases do not depend on this, because the developer starts those by hand.

## Two designs compared

| | A. The workflow merges | B. The workflow switches on GitHub's auto-merge |
| --- | --- | --- |
| Who checks the gates | The workflow, all at once, just before the merge | The workflow first, then GitHub checks CI again |
| A new commit arrives after the check | The merge is refused. The request names [the commit that the head must match](https://docs.github.com/en/rest/pulls/pulls#merge-a-pull-request) | It can merge without a review. GitHub [switches auto-merge off only when someone without write access pushes](https://docs.github.com/en/repositories/configuring-branches-and-merges-in-your-repository/configuring-pull-request-merges/managing-auto-merge-for-pull-requests-in-your-repository), and our agents have write access |
| A `hold` label is added late | It counts until a moment before the merge | It does nothing, unless another workflow reacts to it |
| The ruleset still applies | Yes. No one can bypass it, this workflow included | Yes |
| Settings to change | The variable | The variable. Auto-merge is already allowed |

**A is recommended** because of the second row. The commit that was checked is the commit that merges.

A third idea was left out: a second required check, `facto/gate`, that the workflow sets. It would also stop a merge by hand before the gates are met. But a check from GitHub Actions is named after its job, and a pull request can change its own copy of a workflow. So it could report one under any name, and the ruleset alone could not trust it. (Reasoned, not tried.) It is worth another look if merges by hand ever go wrong.

## Permissions

Two jobs. The first decides and can change nothing. The second runs only if the first says yes. The permissions are the ones GitHub lists [for each request](https://docs.github.com/en/rest/authentication/permissions-required-for-github-apps).

| Job | Permission | Why |
| --- | --- | --- |
| Decide | `contents: read` | Check out `main` |
| | `pull-requests: read` | Files, labels, state, comments |
| | `issues: read` | The labels on the linked issue |
| | `checks: read` | The result of `check` |
| Merge | `contents: write` | Merge |
| | `pull-requests: write` | Say in a comment what was merged and why |
| | `actions: write` | Start CI on `main` afterwards |
| | `issues: read` | Read the labels again |

The merge job runs no program from the repo beyond the merge request itself. It has no stored secret. Permissions that are not listed [are off](https://docs.github.com/en/actions/reference/workflows-and-actions/workflow-syntax#permissions).

## How does it know that two reviews are done?

It reads the reviewers' comments. Each one starts with the role, the round, the pull request and the commit, and then the verdict. The workflow counts a comment only if it was posted by the developer's account.

**This proves less than it seems to.** Every agent posts as the developer's account ([spike 1](01-commit-status.md)), and a separate review session does too ([spike 4](04-separate-session.md)). So the workflow knows that a comment in the right form exists. It cannot know that a reviewer wrote it. The builder's session could write both.

The brief accepts this: the gates protect against mistakes and drift, not against a determined agent. What limits the damage is the rest of the list. A faked review can only merge a change that the rules from `main` call low risk, which leaves the protected paths and the existing tests alone.

Closing the gap means running the reviewers somewhere the builder's session has no hold on, under another account. That costs money for each review, or a second account. It is not proposed now.

**A reviewed commit is often not the one that merges.** `main` must be merged into a branch or the branch moved onto it before the merge, and that makes a new commit. Pull request 36 needed this today. The workflow should accept an older review only if the whole diff is the same, with the unchanged lines around each change and with its spaces. Otherwise a new review is needed.

Comparing only the added and removed lines is not enough. Review of this page proved it: the same three lines, `if dryRun`, `return nil` and a bracket, stop a delete when they stand before it and do nothing when they stand after it. Both versions passed `make check`. `git patch-id --verbatim` compares the diff with the lines around it. It can still miss a move between two places that look alike, so the position should be compared as well, after allowing for what `main` added.

If that turns out to be hard to get right, the simple rule is the safe one: a new commit needs a new review.

## Questions from earlier spikes

- **From [spike 1](01-commit-status.md): which gate for a private project, where checks run in a session?** Its option 2, where a small workflow posts the status, fits this design: the same workflow could do it. Option 3, a checker with its own identity, is the only one that proves who checked. The choice stays open until stage 3.
- **From spike 1: can a status called `check` satisfy the ruleset?** Not tried. The ruleset accepts the name only from GitHub Actions. But a workflow on any branch also counts as GitHub Actions, so the workflow here must look at which run a `check` came from.
- **From [spike 4](04-separate-session.md): could a review session start from `main`?** It could, if this workflow called the trigger's address. The key for it would be a stored secret, and the design has none. It stays open.

## How it could fail, and what stops it

| What goes wrong | What stops a bad merge |
| --- | --- |
| The pull request edits the risk rules, the workflow or `make check` | The rules on `main` are used, and all of those are protected paths, so it is high risk |
| A commit is pushed during the check | The merge names one commit and GitHub refuses any other |
| `main` moves on during the check | The ruleset needs an up-to-date branch, so GitHub refuses the merge |
| A comment holds text that looks like a command | Text is data. It is never put in a command line |
| A stranger posts a comment that says both reviews passed | Only the developer's account counts |
| The same lines are moved to another place after the review | The whole diff is compared, with its context, or a new review is needed |
| The risk was raised on the issue but not on the pull request | Both are read, and a gate 2 comment that says low is required |
| **A branch has a workflow that reports a `check` of its own, or that merges a pull request itself** | **Nothing for the second.** Any pushed workflow can [give itself permission to write](https://docs.github.com/en/actions/reference/workflows-and-actions/workflow-syntax#permissions). The ruleset still wants a green `check`. This is true today as well. (Reasoned, not tried) |
| **The builder fakes both reviews** | **Nothing stops the merge itself.** Only low-risk paths can be reached |
| **A harmful change stays inside the low-risk paths** | **Only the reviewers.** `cmd/**` and `internal/**` are low risk and hold the product's code |
| **A test in the pull request acts as the developer** while a reviewer runs `make check` ([spike 4](04-separate-session.md) saw this) | **Nothing.** It could post both reviews itself. This is true of reviews today as well |
| A new `docs/CLAUDE.md` tells the reviewers what to think | `make check` refuses such a file, and it is a protected path in every folder |
| A bug in the workflow merges too much | The off switch, and a revert. It should run for a week in a mode that only says what it would have done |
| GitHub's API fails or an answer is missing | No merge. Unknown counts as no |

The four rows in bold are the real price of this automation.

## What the developer has to decide

1. **Approve design A, or not at all?** Merging by hand works and costs about one message for each pull request.
2. **When?** The brief puts automatic merging in stage 3. This repo could have it earlier, and its value grows with the number of low-risk pull requests. Suggestion: in stage 2, when the risk rules become code as `facto risk`, so that they are written once.
3. **Is `cmd/**` and `internal/**` as low risk still right** once nobody looks before the merge? Suggestion: start with `.md` files only, in `docs/**`, and `README.md` and `CHANGELOG.md`. A Go file in `docs/` would still be run by `make check`. Widen it after a month.
4. **Is a week of only reporting enough** before it may merge?

Two rules had to change before any of this is built. One is done, and the other is a high-risk change of its own:

- **Done:** every `CLAUDE.md`, `CLAUDE.local.md`, `AGENTS.md` and `.claude` folder is a protected path, wherever it is. See [the risk rules](../process.md#risk-rules).
- **Still to do:** the gate 2 comment becomes part of the process, in a fixed form.

Settings to change, if it is approved: add the variable `FACTO_AUTOMERGE` with the value `off`, and set it to `on` at the end of the trial. The ruleset stays as it is.

## To test first, when it is built

- Does a merge by the built-in token close the linked issue and delete the branch, as a merge by hand does?
- Does starting CI on `main` with `workflow_dispatch` save a cache that pull requests can read?
- Is the merge really refused when the head commit has changed, and when `main` has moved on?
- Can a cloud session change `FACTO_AUTOMERGE`? It must not be able to.
- Does a run that has already started see a new value of `FACTO_AUTOMERGE`?
- What does the ruleset do when one commit has two `check` results?
- Does the comparison of two diffs catch every kind of move?
