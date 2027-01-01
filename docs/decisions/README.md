# Decisions

One short record for each big choice: what was decided, why, what it costs, and whether it is in force today. Open a record to see its state today. Most of the decisions come from section 10 of the [kickoff brief](../kickoff.md). [process.md](../process.md) lists how each later decision differs from the brief.

Each record has the same parts: a summary, then Status, Context, Decision, Consequences and State today.

| # | Decision |
| --- | --- |
| 1 | [Scripts control the process, agents do the thinking](0001-scripts-control-the-process.md) |
| 2 | [GitHub Issues hold the intent](0002-github-issues-hold-the-intent.md) |
| 3 | [The approved spec is saved in the repo](0003-the-approved-spec-is-saved-in-the-repo.md) |
| 4 | [Agents run in Claude Code cloud sessions](0004-agents-run-in-claude-code-cloud-sessions.md) |
| 5 | [The factory never depends on hosted CI](0005-the-factory-never-depends-on-hosted-ci.md) |
| 6 | [The builder never checks or reviews its own work](0006-the-builder-never-reviews-its-own-work.md) |
| 7 | [Risk is scored by fixed rules](0007-risk-is-scored-by-fixed-rules.md) |
| 8 | [Small commits, deploy when the whole ticket is done](0008-small-commits-deploy-when-the-ticket-is-done.md) |
| 9 | [Projects pull factory updates through a pull request](0009-projects-pull-factory-updates-through-a-pr.md) |
| 10 | [Logs and project config stay private, the engine is public](0010-logs-and-config-stay-private.md) |
| 11 | [GitHub, Vercel and Claude Code first, each behind a small interface](0011-github-vercel-and-claude-code-first.md) |
| 12 | [This repo is built by the factory's own rules, from the first pull request](0012-this-repo-is-built-by-its-own-rules.md) |
| 13 | [One check command, run in two places](0013-one-check-command-run-in-two-places.md) |
| 14 | [Pull request CI has a 30-second budget](0014-ci-has-a-30-second-budget.md) |
| 15 | [Docs describe what exists, and planned work is labelled](0015-docs-describe-what-exists.md) |
| 16 | [The build is measured in public, from the first pull request](0016-the-build-is-measured-in-public.md) |
| 17 | [Releases are versioned, approved by the developer and cut by a workflow](0017-releases-are-versioned-and-approved.md) |
| 18 | [The yap skill is included unchanged, and measured before it joins the factory](0018-the-yap-skill-is-included-unchanged.md) |
| 19 | [Go, with the standard library first](0019-go-with-the-standard-library-first.md) |
| 20 | [The MIT licence](0020-mit-licence.md) |
| 21 | [Both size rules are removed](0021-size-rules-removed.md) |
| 22 | [Only the repo owner's account can add to the spec](0022-only-the-owner-adds-to-the-spec.md) |
| 23 | [Every agent runs on Opus 5.6](0023-every-agent-runs-on-opus.md) |
| 24 | [Release with plain `go build` and the `gh` command](0024-release-with-go-build-and-gh.md) (proposed) |

Records 1 to 18 are the rows of the brief. Records 19 to 23 are decisions made since. Record 24 is a proposal that the developer has not decided on.
