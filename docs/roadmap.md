# Roadmap

The factory is built in five stages. **The pieces of stage 0 listed below are done.** The [stage report](reports/stage-0.md) says what the stage showed and which parts of the brief are not built. The developer decides whether the stage is finished. Two proposals wait for a decision as well. No version has been released.

Each pull request that finishes a piece of a stage updates this page in the same pull request.

## Stages

A stage does not start until the one before it meets its "done when". The stages come from section 20 of the [kickoff brief](kickoff.md).

| Stage | Goal | Done when | Release | State |
| --- | --- | --- | --- | --- |
| 0. Repo, gates and proof | Set up the repo and prove the risky assumptions | The repo is set up, the spikes are written up and both proposals are ready | None | **Waiting for the developer's decision** |
| 1. One ticket, start to finish | Issue to pull request, with logging and full checks | One real issue becomes a pull request, a separate session has checked it, and `facto report` shows what it cost | `v0.1.0` | Not started |
| 2. Trust | Separate tests, two reviewers and risk gates as `facto` commands | Planted bugs are caught, and review always stops by round two | `v0.2.0` | Not started |
| 3. Hands-off | Automatic merge for low risk; Vercel deployment and rollback | A low-risk ticket goes live unaided, and a forced failure rolls back | `v0.3.0` | Not started |
| 4. Improve and share | Replays, A/B tests, `init` and `update` | One agent or skill change is accepted or rejected using data, and a second project uses the factory | `v0.4.0` | Not started |

Every stage ends with a stage report. From stage 1, it also ends with a release. `v1.0.0` comes once a second project has taken an update and the config format has stopped changing.

## Stage 0

The pieces come from section 1 of the brief. The rule checks are an extra piece, split out of the hygiene work. So is the rule on someone else's code, which the stage report suggested.

| Piece | State | Where |
| --- | --- | --- |
| Skeleton: `facto version`, `make check`, CI | Done | [#2](https://github.com/AdamAkhlaq/factory-of-one/pull/2) |
| Hygiene files and repo settings | Done | [#5](https://github.com/AdamAkhlaq/factory-of-one/pull/5) |
| The process: `CLAUDE.md`, agent files, the `yap` skill, `process.md` | Done | [#8](https://github.com/AdamAkhlaq/factory-of-one/pull/8) |
| Checks that enforce the rules for every pull request | Done | [#11](https://github.com/AdamAkhlaq/factory-of-one/pull/11) |
| Docs: architecture page | Done | [#14](https://github.com/AdamAkhlaq/factory-of-one/pull/14) |
| Docs: decision records | Done | [#16](https://github.com/AdamAkhlaq/factory-of-one/pull/16), [#19](https://github.com/AdamAkhlaq/factory-of-one/pull/19) |
| Docs: roadmap and docs index | Done | [#23](https://github.com/AdamAkhlaq/factory-of-one/pull/23) |
| Six spikes, one pull request each | Done | See below |
| Build metrics: `scripts/build-metrics`, the first data, the metrics page | Done | See [the page](metrics.md) |
| Stage 0 report | Done | See [the report](reports/stage-0.md) |
| Rule: never run someone else's code in a session | Done | [process.md](process.md#code-from-someone-else) |
| Proposal: merging low-risk pull requests without the developer | Written, waiting for the developer's decision | [Spike 6](spikes/06-merge-automation.md). Nothing is built |
| Proposal: the release plan | Written, waiting for the developer's decision | [releasing.md](releasing.md). Nothing is built |

### Spikes

Each spike is a small experiment with a written result. They come from section 17 of the brief.

| # | Question | State |
| --- | --- | --- |
| 1 | Can a cloud session mark a commit as passed? | Done: no. See the [write-up](spikes/01-commit-status.md) |
| 2 | Do subagents really run on the model and effort asked for? | Done: yes for the model. See the [write-up](spikes/02-model-and-effort.md) |
| 3 | What usage data can we get? | Done. See the [write-up](spikes/03-usage-data.md) |
| 4 | Can a separate session do the review? | Done: yes, with limits. See the [write-up](spikes/04-separate-session.md) |
| 5 | How fast is CI? | Done: within the budget. See the [write-up](spikes/05-ci-speed.md) |
| 6 | How should low-risk pull requests merge without the developer? Design only | Written. See the [proposal](spikes/06-merge-automation.md) |

## What is next

The developer reads the [stage 0 report](reports/stage-0.md) and decides three things: whether stage 0 is done, which of the other suggested changes to make, and what happens to the two proposals. Then stage 1 gets a plan.

## Known gaps

Review leaves minor points that were not fixed. They are tracked as issues with the [`backlog` label](https://github.com/AdamAkhlaq/factory-of-one/issues?q=is%3Aissue+label%3Abacklog), one per pull request at most.
