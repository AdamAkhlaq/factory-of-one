# Stage 0 report

**The repo, its gates and its docs are in place, and all six spikes are written up. One of them failed: a cloud session cannot mark a commit as passed, so the gate planned for private projects has to change.** Two proposals are ready for the developer: how versions are released, and how low-risk pull requests could merge alone.

Written on 1 January 2027. It covers the 17 pull requests merged from 30 December 2026 until then, and not its own. It suggests changes and makes none. The rules that changed are listed at the end.

## What was built

| Piece | Pull requests |
| --- | --- |
| `facto version`, `make check` and CI | [#2](https://github.com/AdamAkhlaq/factory-of-one/pull/2) |
| Hygiene files, and the repo settings that the developer applied | [#5](https://github.com/AdamAkhlaq/factory-of-one/pull/5) |
| [The process](../process.md), `CLAUDE.md`, the agent files and the `yap` skill | [#8](https://github.com/AdamAkhlaq/factory-of-one/pull/8) |
| Checks that enforce the rules for every pull request | [#11](https://github.com/AdamAkhlaq/factory-of-one/pull/11) |
| The architecture page, decision records 1 to 23, the roadmap and the index | [#14](https://github.com/AdamAkhlaq/factory-of-one/pull/14), [#16](https://github.com/AdamAkhlaq/factory-of-one/pull/16), [#19](https://github.com/AdamAkhlaq/factory-of-one/pull/19), [#23](https://github.com/AdamAkhlaq/factory-of-one/pull/23), [#36](https://github.com/AdamAkhlaq/factory-of-one/pull/36) |
| Six spikes | [#25](https://github.com/AdamAkhlaq/factory-of-one/pull/25), [#29](https://github.com/AdamAkhlaq/factory-of-one/pull/29), [#32](https://github.com/AdamAkhlaq/factory-of-one/pull/32), [#41](https://github.com/AdamAkhlaq/factory-of-one/pull/41), [#44](https://github.com/AdamAkhlaq/factory-of-one/pull/44), [#45](https://github.com/AdamAkhlaq/factory-of-one/pull/45) |
| [The release plan](../releasing.md) and decision record 24, both proposals | [#43](https://github.com/AdamAkhlaq/factory-of-one/pull/43) |
| [The build metrics](../metrics.md) | [#47](https://github.com/AdamAkhlaq/factory-of-one/pull/47) |

**Not built, on purpose:** the factory itself. `facto` can only print its version. Nothing is released, and nothing merges by itself.

**Not built, though the brief describes it for this repo:**

- **A linter.** `make check` runs `go vet` and nothing stronger.
- **A nightly job** for slow checks: known vulnerabilities, deeper analysis and the syntax of the diagrams.
- **A script that rejects a blocker without proof.** The coordinator does that by hand.
- **Planted bugs** to measure the reviewers. The plan has them in stage 2.

## What the spikes showed

| # | Question | Result |
| --- | --- | --- |
| 1 | [Can a cloud session mark a commit as passed?](../spikes/01-commit-status.md) | **Failed.** The session's own proxy refuses it. And GitHub shows almost everything an agent does as the developer's, so a pass would not prove who checked |
| 2 | [Do subagents run on the model and effort asked for?](../spikes/02-model-and-effort.md) | **Yes for the model.** The effort can only be seen as sent, not as applied |
| 3 | [What usage data can we get?](../spikes/03-usage-data.md) | **Enough for each agent.** The files it comes from have no documented format, and lack most input tokens |
| 4 | [Can a separate session do the review?](../spikes/04-separate-session.md) | **Yes, with little gain.** It cost more than twice as much as a subagent, and nobody can prove on GitHub that it was separate. A trigger was described, not tried |
| 5 | [How fast is CI?](../spikes/05-ci-speed.md) | **Within the budget, and getting slower.** The saved cache is never refreshed |
| 6 | [How should low-risk pull requests merge alone?](../spikes/06-merge-automation.md) | **Possible, at a price.** One workflow could do it safely against mistakes, but not against an agent that means harm |

## The numbers

All but the last three come from [the metrics page](../metrics.md), which has the rest.

| What | Value |
| --- | --- |
| CI passed on the first push | 16 of 17 |
| Passed review in one round | 3 of 17 |
| Blockers still open after round two | 3 of 17 |
| Blockers raised | 26 by Reviewer A, 11 by Reviewer B |
| Blockers that only one of the two found | 28 |
| High risk | 8 of 17 |
| Times the work stopped for the developer | 30, a median of 1 for each pull request |
| From issue opened to merged, median | 0.9 hours |
| CI time, last [50 pull request runs](https://github.com/AdamAkhlaq/factory-of-one/actions/workflows/ci.yml?query=event%3Apull_request) | Median 21 seconds, 95th percentile 28 |
| Their time in the queue | Median 2 seconds, 95th percentile 3 |
| Cost of the whole session, as it estimates itself | About 189 US dollars, when this report was begun |

- **The CI times differ a little from the metrics page,** which counts the last run before each merge. These follow section 6 of the brief. Ten of the 50 runs come from the experiment in spike 5, and five of those had no cache on purpose.
- **The cost of one pull request is unknown.** The total covers building, reviews and chat. About 145 dollars of it went to Fable 5.2, before the model changed. [Spike 3](../spikes/03-usage-data.md) explains where the figure comes from.

## What surprised us

**CI was almost always green, and review still found something.** 16 pull requests passed CI on the first push. 13 of those had a blocker in round one.

**Most blockers were about words.** This is how the 37 split, as the coordinator sorted them. A blocker that both reviewers raised counts twice.

| What was wrong | Reviewer A | Reviewer B | Pull requests |
| --- | --- | --- | --- |
| A page said something wrong or unproven, or left something out | 18 | 3 | [#5](https://github.com/AdamAkhlaq/factory-of-one/pull/5), [#8](https://github.com/AdamAkhlaq/factory-of-one/pull/8), [#16](https://github.com/AdamAkhlaq/factory-of-one/pull/16), [#19](https://github.com/AdamAkhlaq/factory-of-one/pull/19), [#25](https://github.com/AdamAkhlaq/factory-of-one/pull/25), [#32](https://github.com/AdamAkhlaq/factory-of-one/pull/32), [#36](https://github.com/AdamAkhlaq/factory-of-one/pull/36), [#43](https://github.com/AdamAkhlaq/factory-of-one/pull/43), [#44](https://github.com/AdamAkhlaq/factory-of-one/pull/44), [#45](https://github.com/AdamAkhlaq/factory-of-one/pull/45) |
| A fault in code, a test or a generated page | 8 | 2 | [#2](https://github.com/AdamAkhlaq/factory-of-one/pull/2), [#11](https://github.com/AdamAkhlaq/factory-of-one/pull/11), [#47](https://github.com/AdamAkhlaq/factory-of-one/pull/47) |
| A hole in a plan, a rule or a prompt | 0 | 6 | [#8](https://github.com/AdamAkhlaq/factory-of-one/pull/8), [#41](https://github.com/AdamAkhlaq/factory-of-one/pull/41), [#43](https://github.com/AdamAkhlaq/factory-of-one/pull/43), [#45](https://github.com/AdamAkhlaq/factory-of-one/pull/45) |

**The two reviewers find different things.** Reviewer B found every hole in a plan, and Reviewer A most of the wrong claims.

**Fixes bring new faults.** Five blockers came in round two, in [#11](https://github.com/AdamAkhlaq/factory-of-one/pull/11), [#19](https://github.com/AdamAkhlaq/factory-of-one/pull/19), [#43](https://github.com/AdamAkhlaq/factory-of-one/pull/43), and all five were about the fixes from round one. Yet nobody looks at fixes made after the last review. Six pull requests were merged with such a fix: [#11](https://github.com/AdamAkhlaq/factory-of-one/pull/11), [#14](https://github.com/AdamAkhlaq/factory-of-one/pull/14), [#19](https://github.com/AdamAkhlaq/factory-of-one/pull/19), [#23](https://github.com/AdamAkhlaq/factory-of-one/pull/23), [#29](https://github.com/AdamAkhlaq/factory-of-one/pull/29), [#43](https://github.com/AdamAkhlaq/factory-of-one/pull/43).

**Code in a pull request runs with the developer's account.** In [spike 4](../spikes/04-separate-session.md), a reviewer wrote a test in their own copy, as a pull request could, and ran the checks. The test asked GitHub who it was, and the answer was an administrator of this repo. The session's proxy blocks some actions, but not comments, labels or pushes.

**The reviewed commit is often not the merged one.** It differed for 11 of the 17: the six above, and five where `main` had moved on first (16, 36, 44, 45 and 47).

**Our own check can miss a fault.** The rules in `make check` read only files that git tracks. So a broken link in a new page passed on the builder's machine and failed in CI, in [#47](https://github.com/AdamAkhlaq/factory-of-one/pull/47).

## What should change in the design

The most important first. Each one is for the developer to decide, and would be its own pull request.

| # | Change | Why | What it costs |
| --- | --- | --- | --- |
| 1 | **Decide how far to trust an agent.** Before stage 3, give the merge step or the checker an identity that agents cannot use | The gates stop mistakes and drift. They do not stop an agent that sets out to get around them | A second account or a GitHub App, a stored key and new settings. Until then, the risk is accepted |
| 2 | **Change the gate for private projects.** For stage 1, the checking session posts a comment in a fixed form, and the merge step asks for it | Spike 1 showed that the planned gate cannot be built | Little work. But any session can post that comment, the builder's too, and GitHub would not block a merge by hand |
| 3 | **Never run a stranger's code in a session.** No `make check` there on a pull request from a fork | It would run as the developer | One line in the process, which is a high-risk change. Nothing would enforce it, and for our own pull requests the danger stays |
| 4 | **Protect every file that can instruct an agent,** in any folder: `CLAUDE.md`, `CLAUDE.local.md` and `.claude` | A new `docs/CLAUDE.md` is low risk today | One small high-risk change to the risk rules |
| 5 | **Give fixes made after the last review a rule.** For example, a change to code, tests or rules gets one more look at that change only | Six of 17 were merged with a fix that nobody reviewed | One more short review on some pull requests. It bends the limit of two rounds |
| 6 | **Refresh the CI cache** on every merge to `main` | One new import can make a run almost as slow as having no cache, which costs about 8 seconds | One small high-risk change to the workflow |
| 7 | **Make `make check` warn about files that git does not track** | It hid a fault once | A few lines and a test. High risk, because it touches `scripts/**` |
| 8 | **Remove the docs-only fast path** | It saves about 1.2 seconds and was unsafe once | One high-risk change that removes code. Runs without a cache get up to 4 seconds slower for docs-only changes |

Suggested before stage 1 starts: 3, 4 and 6, which are small. Change 2 belongs in the plan for stage 1.

## Is stage 0 done?

The brief has two tests. **The one in section 1 is met. The one in section 20 is not fully met.**

Section 1 asks for three things:

| Condition | Met? |
| --- | --- |
| Every pull request is merged, or waits on the developer with a clear reason | **Yes,** once this report is merged. No other pull request was open when it was written |
| Every spike has a written result | **Yes.** One failed, and it says so |
| CI meets the budget, or the report says why not | **Yes.** The median is 21 seconds against a limit of 30. The stretch goal is met too: the 95th percentile is 28. A linter would use some of the room that is left |

Section 20 is wider. It asks for the spikes, both proposals, and the repo set up to sections 3 to 9 of the brief. The spikes and the proposals are there. The four missing pieces under "What was built" fall short of the rest. The developer has already agreed that planted bugs can wait. The linter, the nightly job and the script are open.

The brief also says not to start a stage until the one before it meets its test. So the developer either accepts those three gaps or has them built first.

Small points that review left open are in the [backlog](https://github.com/AdamAkhlaq/factory-of-one/issues?q=is%3Aissue+label%3Abacklog).

## What waits for the developer

**To decide:**

1. Is stage 0 done as it stands, or should the linter, the nightly job or the script come first?
2. Which of the eight changes above should be made, and which before stage 1?
3. [The release plan](../releasing.md#what-the-developer-has-to-decide): approve it? It has four questions.
4. [Merging without the developer](../spikes/06-merge-automation.md#what-the-developer-has-to-decide): approve it, and when? It has four questions.

**To check,** because no session could:

- Three settings cannot be read from a session: Dependabot alerts, the read-only Actions token, and approval for workflows from forks.
- No session could look at how GitHub draws the diagrams on the docs pages.
- Spike 4's trigger has not been tried. Its prompt has small faults to fix first, in [#42](https://github.com/AdamAkhlaq/factory-of-one/issues/42).

## Reference: every rule that changed

The developer decided each one, in the session chat. [The process page](../process.md#differences-from-the-brief) says how each differs from the brief.

| Rule now | Why it changed |
| --- | --- |
| [No limit on size](../decisions/0021-size-rules-removed.md). It was: split at 400 lines, and more is high risk | Writing tests first passed 400 lines with tests alone |
| [Every agent runs on Opus 5.6](../decisions/0023-every-agent-runs-on-opus.md), not Fable 5.2. The effort is still `high` | The developer's instruction |
| [Only the owner's account can add to a spec](../decisions/0022-only-the-owner-adds-to-the-spec.md) | Reviewer B showed that any stranger could |
| A docs-only change skips format, vet and build, but never the tests | Both reviewers showed that the first version could break `main` |
| The coordinator merges a pull request when the developer says so, each time anew | The developer's instruction |
| The developer applies the repo settings | A session can change only labels |
| Tests come first only where a command or a check changes behaviour | Nothing else has behaviour to test |
| Gate 1 is given in the chat and quoted on the issue | An agent could post an approval on GitHub from the developer's account |
| The next plan may be posted while a pull request waits | The developer's wait is then not wasted |
| In round two, a reviewer is also given its own first comment | It starts fresh, and has to know what to check again |
| Commits are written as "Claude", with no link to the session | The repo is public |
| A folder arrives with its first real file | No placeholder files |
| The docs set was split into four pull requests | To keep each one easy to review |
| Spike 2 could start one agent on another model | It could not test the question without that |
| Planted bugs wait for a later stage | Stage 2 is the one that is judged by them |

Four open questions were also settled: Go, the MIT licence, public usage figures, and no limit on usage.
