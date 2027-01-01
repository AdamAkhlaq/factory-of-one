# Build metrics

How the build of the factory is going, in numbers. Do not edit this page by hand. `go run ./scripts/build-metrics` builds it from [the data](metrics/data.jsonl), which has one line for each merged pull request.

- **Exact** numbers come from GitHub, or were counted one by one in the run records.
- **Estimated** numbers were noted by hand, or come from a source that is known to miss something.
- **"Rests on"** says how many of the pull requests the number is known for. An unknown value is never counted as zero.
- These numbers are for watching and not for hitting. Only the CI time has a target.

The newest merge in the data is [#47](https://github.com/AdamAkhlaq/factory-of-one/pull/47), on 1 January 2027.

## How fast does work move?

| What | Value | Kind | Rests on |
| --- | --- | --- | --- |
| Pull requests merged | 17 | Exact | 17 of 17 |
| Merged per week | unknown until the data covers a week | Exact | 0 of 17 |
| From issue opened to merged, median | 0.9 hours | Exact | 17 of 17 |
| From pull request opened to merged, median | 0.6 hours | Exact | 17 of 17 |
| Waiting for the developer, in each pull request, median | 37.9 minutes | Estimated | 7 of 17 |
| Changed lines, median | 236 | Exact | 17 of 17 |

## How often is the first attempt right?

| What | Value | Kind | Rests on |
| --- | --- | --- | --- |
| CI passed on the first push | 16 of 17 | Exact | 17 of 17 |
| Built in one attempt | 3 of 17 | Exact | 17 of 17 |
| Passed review in one round | 3 of 17 | Exact | 17 of 17 |
| Build attempts, median | 2 | Exact | 17 of 17 |
| Review rounds, median | 2 | Exact | 17 of 17 |
| Blockers were still open after round two | 3 of 17 | Exact | 17 of 17 |

## Are the reviewers useful?

| What | Value | Kind | Rests on |
| --- | --- | --- | --- |
| Blockers from Reviewer A, who checks the spec | 26 | Exact | 17 of 17 |
| Blockers from Reviewer B, who checks the risk | 11 | Exact | 17 of 17 |
| Blockers that only one of the two found | 28 | Exact | 17 of 17 |
| Minor points from Reviewer A | 151 | Exact | 17 of 17 |
| Minor points from Reviewer B | 127 | Exact | 17 of 17 |

A blocker that both reviewers raised counts once for each of them, and one that was raised in both rounds counts twice.

## How much needs the developer?

| What | Value | Kind | Rests on |
| --- | --- | --- | --- |
| High risk, so the plan needs approval | 8 of 17 | Exact | 17 of 17 |
| Times the work stopped for the developer | 30 | Exact | 17 of 17 |
| Stops in each pull request, median | 1 | Exact | 17 of 17 |

## What does it cost?

| What | Value | Kind | Rests on |
| --- | --- | --- | --- |
| Cost of each pull request, median | unknown | Estimated | 0 of 17 |
| Tokens of each pull request, all agents, median | unknown | Estimated | 0 of 17 |
| Tokens of each pull request, subagents only, median | 3,231,672 | Estimated | 9 of 17 |
| Agent time of each pull request, subagents only, median | 12 minutes | Estimated | 15 of 17 |

- Token figures from before pull request 25 are not totals, so they are not in the data and are never added up.
- A session does not report the coordinator's own use for each pull request. Most tokens are text that is read again from a cache, which is cheap.
- [Spike 3](spikes/03-usage-data.md) explains where better figures can come from.

## Is CI fast?

| What | Value | Kind | Rests on |
| --- | --- | --- | --- |
| Job time, p50 (the median) | 20 seconds | Exact | 17 of 17 |
| Job time, p95 | 29 seconds | Exact | 17 of 17 |

The target is a median of 30 seconds or less. This counts the last run before each merge.

## Does `yap` help at the intent stage?

Split by how the issue started. These are counts of a handful of issues, so they prove nothing yet. Every number is exact.

| Started from | Pull requests | Build attempts, median | Review rounds, median | Stops, median | Issue changes after the build began, median | Blockers caused by a gap in the issue, median |
| --- | --- | --- | --- | --- | --- | --- |
| brief | 16 | 2 | 2 | 1 | 0 | 0 |
| plain request | 1 | 2 | 2 | 2 | 0 | 0 |
| yap | 0 | unknown | unknown | unknown | unknown | unknown |

## The trend by stage

Every number is exact.

| Stage | Pull requests | Build attempts, median | Review rounds, median | Stops, median | CI job time, median |
| --- | --- | --- | --- | --- | --- |
| 0 | 17 | 2 | 2 | 1 | 20 seconds |

## Every pull request

Every number is exact.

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
| [#41](https://github.com/AdamAkhlaq/factory-of-one/pull/41) | docs: add the write-up for spike 4 | low | 2 | 2 | 0 and 1 | 1 | 20 |
| [#43](https://github.com/AdamAkhlaq/factory-of-one/pull/43) | docs: propose how the factory is released | high | 3 | 2 | 1 and 3 | 3 | 21 |
| [#44](https://github.com/AdamAkhlaq/factory-of-one/pull/44) | docs: add the write-up for spike 5 | low | 2 | 2 | 1 and 0 | 1 | 27 |
| [#45](https://github.com/AdamAkhlaq/factory-of-one/pull/45) | docs: propose how low-risk pull requests merge | high | 2 | 2 | 3 and 1 | 2 | 21 |
| [#47](https://github.com/AdamAkhlaq/factory-of-one/pull/47) | feat: add the build metrics | high | 2 | 2 | 3 and 1 | 2 | 13 |

## What is not here yet

- **Reverts, and fixes within 7 days of a merge.** No record names them yet.
- **Cost and time for each role.** They come with `facto log`, planned for stage 1.
- **Blockers downgraded for lack of proof.** The older records name them only sometimes.
- **Queue time in CI.** Only the oldest records hold it.
- **The share merged without the developer.** That automation is not built, and no record says it in a fixed form.
- **Questions asked before an issue was approved, and plans changed at gate 1.** No record holds them. They belong to the question about `yap`.
