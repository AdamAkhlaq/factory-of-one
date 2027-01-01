# Build metrics

How the build of the factory is going, in numbers. Do not edit this page by hand. `go run ./scripts/build-metrics` builds it from [the data](metrics/data.jsonl), which has one line for each merged pull request.

- **Exact** numbers come from GitHub, or were counted one by one in the run records.
- **Estimated** numbers were noted by hand, or come from a source that is known to miss something.
- **"Rests on"** says how many of the pull requests the number is known for. An unknown value is never counted as zero.
- These numbers are for watching and not for hitting. Only the CI time has a target.

The newest merge in the data is [#36](https://github.com/AdamAkhlaq/factory-of-one/pull/36), on 1 January 2027.

## How fast does work move?

| What | Value | Kind | Rests on |
| --- | --- | --- | --- |
| Pull requests merged | 12 | Exact | 12 of 12 |
| Merged per week | unknown, because the data covers less than a week | Exact | 12 of 12 |
| From issue opened to merged, median | 1.6 hours | Exact | 12 of 12 |
| From pull request opened to merged, median | 0.7 hours | Exact | 12 of 12 |
| Waiting for the developer, in each pull request, median | 37.9 minutes | Estimated | 7 of 12 |
| Changed lines, median | 264 | Exact | 12 of 12 |

## How often is the first attempt right?

| What | Value | Kind | Rests on |
| --- | --- | --- | --- |
| CI passed on the first push | 12 of 12 | Exact | 12 of 12 |
| Built in one attempt | 3 of 12 | Exact | 12 of 12 |
| Passed review in one round | 3 of 12 | Exact | 12 of 12 |
| Build attempts, median | 2 | Exact | 12 of 12 |
| Review rounds, median | 2 | Exact | 12 of 12 |
| Blockers were still open after round two | 2 of 12 | Exact | 12 of 12 |

## Are the reviewers useful?

| What | Value | Kind | Rests on |
| --- | --- | --- | --- |
| Blockers from Reviewer A, who checks the spec | 18 | Exact | 12 of 12 |
| Blockers from Reviewer B, who checks the risk | 5 | Exact | 12 of 12 |
| Blockers that only one of the two found | 16 | Exact | 9 of 12 |
| Minor points from Reviewer A | 102 | Exact | 12 of 12 |
| Minor points from Reviewer B | 90 | Exact | 12 of 12 |

## How much needs the developer?

| What | Value | Kind | Rests on |
| --- | --- | --- | --- |
| High risk, so the plan needs approval | 5 of 12 | Exact | 12 of 12 |
| Times the work stopped for the developer | 21 | Exact | 12 of 12 |
| Stops in each pull request, median | 1 | Exact | 12 of 12 |

## What does it cost?

| What | Value | Kind | Rests on |
| --- | --- | --- | --- |
| Cost of each pull request, median | unknown | Estimated | 0 of 12 |
| Tokens of each pull request, all agents, median | unknown | Estimated | 0 of 12 |
| Tokens of each pull request, subagents only, median | 3,949,149 | Estimated | 4 of 12 |

- Token figures from before pull request 25 are not totals, so they are not in the data and are never added up.
- A session does not report the coordinator's own use for each pull request. Most tokens are text that is read again from a cache, which is cheap.
- [Spike 3](spikes/03-session-data.md) explains where better figures can come from.

## Is CI fast?

| What | Value | Kind | Rests on |
| --- | --- | --- | --- |
| Job time, p50 (the median) | 19 seconds | Exact | 12 of 12 |
| Job time, p95 | 29 seconds | Exact | 12 of 12 |

The target is a median of 30 seconds or less. This counts the last run before each merge.

## Does `yap` help at the intent stage?

Split by how the issue started. These are counts of a handful of issues, so they prove nothing yet. Every number is exact.

| Started from | Pull requests | Build attempts, median | Review rounds, median | Stops, median |
| --- | --- | --- | --- | --- |
| brief | 11 | 2 | 2 | 1 |
| plain request | 1 | 2 | 2 | 2 |
| yap | 0 | unknown | unknown | unknown |

## The trend by stage

| Stage | Pull requests | Build attempts, median | Review rounds, median | Stops, median | CI job time, median |
| --- | --- | --- | --- | --- | --- |
| 0 | 12 | 2 | 2 | 1 | 19 seconds |

## Every pull request

| Pull request | Title | Risk | Build attempts | Review rounds | Blockers, A and B | Stops | CI seconds |
| --- | --- | --- | --- | --- | --- | --- | --- |
| [#2](https://github.com/AdamAkhlaq/factory-of-one/pull/2) | feat: add the skeleton, facto version, make check and CI | high | 2 | 2 | 1 and 1 | 3 | 12 |
| [#5](https://github.com/AdamAkhlaq/factory-of-one/pull/5) | chore: add the hygiene files and record the repo settings | high | 2 | 2 | 1 and 2 | 3 | 9 |
| [#8](https://github.com/AdamAkhlaq/factory-of-one/pull/8) | chore: add the process files, agent definitions and the yap skill | high | 2 | 2 | 2 and 1 | 3 | 16 |
| [#11](https://github.com/AdamAkhlaq/factory-of-one/pull/11) | feat: enforce the pull request rules in make check | high | 3 | 2 | 4 and 0 | 3 | 18 |
| [#14](https://github.com/AdamAkhlaq/factory-of-one/pull/14) | docs: add the architecture page with seven diagrams | low | 1 | 1 | 0 and 0 | 1 | 20 |
| [#16](https://github.com/AdamAkhlaq/factory-of-one/pull/16) | docs: add decision records 1 to 9 | low | 2 | 2 | 2 and 0 | 1 | 16 |
| [#19](https://github.com/AdamAkhlaq/factory-of-one/pull/19) | docs: add decision records 10 to 22 | low | 3 | 2 | 4 and 1 | 1 | 20 |
| [#23](https://github.com/AdamAkhlaq/factory-of-one/pull/23) | docs: add the roadmap and the docs index | low | 1 | 1 | 0 and 0 | 1 | 29 |
| [#25](https://github.com/AdamAkhlaq/factory-of-one/pull/25) | docs: add the write-up for spike 1 | low | 2 | 2 | 1 and 0 | 1 | 26 |
| [#29](https://github.com/AdamAkhlaq/factory-of-one/pull/29) | docs: add the write-up for spike 2 | low | 1 | 1 | 0 and 0 | 1 | 23 |
| [#32](https://github.com/AdamAkhlaq/factory-of-one/pull/32) | docs: add the write-up for spike 3 | low | 2 | 2 | 2 and 0 | 1 | 16 |
| [#36](https://github.com/AdamAkhlaq/factory-of-one/pull/36) | chore: run every agent on Opus 5.6 | high | 2 | 2 | 1 and 0 | 2 | 23 |

## What is not here yet

- **Reverts, and fixes within 7 days of a merge.** No record names them yet.
- **Cost and time for each role.** They come with `facto log`, planned for stage 1.
- **Blockers downgraded for lack of proof.** The older records name them only sometimes.
- **Queue time in CI.** Spike 5 measured it once.
- **Pull requests merged without the developer.** There are none. That automation is not built.
