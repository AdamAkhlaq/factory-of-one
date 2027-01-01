# Spike 1: can a cloud session mark a commit as passed?

**No.** A cloud session cannot post a commit status: its own network proxy refuses the request before it reaches GitHub. And GitHub shows almost everything a session does as the developer's own account, so a status posted that way could not have proved who ran the check.

Run on 31 December 2026, from a Claude Code cloud session, against this repo. The question comes from section 17 of the [kickoff brief](../kickoff.md).

## Why it matters

The plan for a private project is that a fresh cloud session runs the check command and records the pass where a ruleset can require it. [Decision 5](../decisions/0005-the-factory-never-depends-on-hosted-ci.md) and [decision 13](../decisions/0013-one-check-command-run-in-two-places.md) both rest on that. The brief's design has the session mark the commit as passed, and a commit status was the way to try.

## What was run

### 1. Post a status

The target was an empty commit on the spike's own branch, so the status could touch nothing else.

```sh
gh api -X POST repos/AdamAkhlaq/factory-of-one/statuses/bca4c02ac89b48b7e7dcf7e1bc0fecb0cac00c09 \
  -f state=success -f context=facto/checks
```

```text
{"message":"Write access to this GitHub API path is not permitted through this proxy.","documentation_url":"https://docs.anthropic.com/en/docs/claude-code/github-actions"}gh: Write access to this GitHub API path is not permitted through this proxy. (HTTP 403)
```

The answer is HTTP 403, and its message says the refusal comes from the session's proxy, not from GitHub. Reading the commit back shows that nothing was posted:

```sh
gh api repos/AdamAkhlaq/factory-of-one/commits/bca4c02ac89b48b7e7dcf7e1bc0fecb0cac00c09/status \
  --jq '{state, total_count}'
```

```json
{"state":"pending","total_count":0}
```

The limit was left alone. Nobody tried another route to post the status.

### 2. Who GitHub shows as the author

No status exists, so GitHub shows no author for one. The rest was read back through the REST API.

| What the session did | Who GitHub shows | Marked as done through the Claude app? |
| --- | --- | --- |
| Opened an issue | `AdamAkhlaq` | Yes |
| Posted a comment | `AdamAkhlaq`, with the association `OWNER` | Yes |
| Opened a pull request | `AdamAkhlaq` | Yes |
| Added a label | `AdamAkhlaq` | Yes |
| Merged a pull request | `AdamAkhlaq` | **No** |
| Pushed a commit to a branch | the GitHub user `claude`, from the commit's author address. GitHub shows the commit as verified | Does not apply |
| The squash commit that a merge creates | `AdamAkhlaq` as author, GitHub's own account `web-flow` as committer, verified | Does not apply |

The mark is the field `performed_via_github_app`, which holds the app `claude`.

Each command is followed by what it printed. Issue 21 is this spike's issue, and its first comment is the coordinator's plan. Pull request 5 is one that [process.md](../process.md) records as merged by the coordinator. The label on pull request 16 was added from this session.

An issue, then a comment:

```sh
gh api repos/AdamAkhlaq/factory-of-one/issues/21 --jq '{author: .user.login, app: .performed_via_github_app.slug}'
gh api repos/AdamAkhlaq/factory-of-one/issues/21/comments --jq '.[0] | {author: .user.login, association: .author_association, app: .performed_via_github_app.slug}'
```

```text
{"app":"claude","author":"AdamAkhlaq"}
{"app":"claude","association":"OWNER","author":"AdamAkhlaq"}
```

A pull request, then its merge:

```sh
gh api repos/AdamAkhlaq/factory-of-one/issues/5 --jq '{author: .user.login, app: .performed_via_github_app.slug}'
gh api repos/AdamAkhlaq/factory-of-one/issues/5/timeline --jq '.[] | select(.event == "merged") | {event, actor: .actor.login, app: .performed_via_github_app.slug}'
```

```text
{"app":"claude","author":"AdamAkhlaq"}
{"actor":"AdamAkhlaq","app":null,"event":"merged"}
```

A label:

```sh
gh api repos/AdamAkhlaq/factory-of-one/issues/16/timeline --jq '.[] | select(.event == "labeled") | {event, actor: .actor.login, app: .performed_via_github_app.slug}'
```

```text
{"actor":"AdamAkhlaq","app":"claude","event":"labeled"}
```

A commit pushed to a branch, then the squash commit of pull request 5:

```sh
gh api repos/AdamAkhlaq/factory-of-one/commits/bca4c02ac89b48b7e7dcf7e1bc0fecb0cac00c09 --jq '{author: .author.login, verified: .commit.verification.verified}'
gh api repos/AdamAkhlaq/factory-of-one/commits/1a3ad8b --jq '{author: .author.login, committer: .committer.login, verified: .commit.verification.verified}'
```

```text
{"author":"claude","verified":true}
{"author":"AdamAkhlaq","committer":"web-flow","verified":true}
```

The check that CI posts is different. It is a check run from the app `github-actions`, and the ruleset requires exactly that source:

```sh
gh api repos/AdamAkhlaq/factory-of-one/commits/1a3ad8b/check-runs --jq '.check_runs[] | select(.name == "check") | {name, app: .app.slug, app_id: .app.id}'
```

```text
{"app":"github-actions","app_id":15368,"name":"check"}
```

## What it means

- **The planned gate for private projects cannot be built as designed.** A session cannot write the status that the ruleset would require.
- **The refusal protects something.** If any session could post a status, the session that built a change could mark its own work as passed. GitHub could not tell it from the checking session, because both act as the developer.
- **GitHub can tell an agent from the developer more often than we assumed.** Issues, comments, pull requests and labels carry the app mark. The brief says GitHub cannot tell the two apart. That held for the merge, and not for the other four actions in the table.
- **GitHub cannot tell one session from another.** Every session shows as the same account through the same app. No field says which session, or which role, did a thing.
- **The author check on spec comments is weaker than it looks.** [Decision 22](../decisions/0022-only-the-owner-adds-to-the-spec.md) accepts a comment from the owner's account. That is every agent as well as the developer.

## The smallest change that keeps the principle

The principle is that a change is checked by something other than its builder, and that the pass is recorded where the merge step can require it. Three ways to keep it, smallest first:

1. **Record the pass as a comment, and enforce it in the merge step.** The checking session posts a comment in a fixed form that names the commit and the result. The step that merges, a person or later `facto`, refuses without it. This needs nothing new. What is lost: GitHub itself no longer blocks the merge, so a merge made by hand on the website skips the gate. And a comment proves no more than a status would have, because any session can post one.
2. **Let a small workflow post the status.** The session still runs the checks. A workflow that runs from `main`, and never runs the pull request's code, turns the recorded result into a status that a ruleset can require. GitHub blocks the merge again. It uses a few seconds of hosted CI for each pull request, which bends decision 5. The same weakness remains: the workflow cannot tell which session wrote the result.
3. **Give the checker its own identity.** Something that is not a cloud session, with its own credentials, runs or confirms the checks and posts the status. That is the only way the status proves who checked. It is the most to set up, and the credentials cannot live in a cloud environment, where every session could use them.

**Suggested:** option 1 for stage 1, because it is enough to prove the flow on one ticket and adds nothing. Decide between 2 and 3 before stage 3, when a private project would merge without the developer. That choice belongs with the merge proposal from spike 6. The decision is the developer's.

## Not tested

- Whether a status named `check` could satisfy the ruleset. None was posted or tried. The ruleset pins the source to GitHub Actions, and the question passes to spike 6.
- Whether a session started another way, such as by a scheduled task, has the same limit.
- Whether the limit can be changed in a setting. The page the refusal links to was not read, because the session could not reach it.
