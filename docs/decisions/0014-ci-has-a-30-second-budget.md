# 14. Pull request CI has a 30-second budget

The CI that blocks a pull request must finish in about 30 seconds.

## Status

Accepted. It is row 14 of section 10 of the [kickoff brief](../kickoff.md).

## Context

Agents wait on every CI run, and so does the developer. Slow checks cost time on every push, and checks that are slow get skipped or worked around.

## Decision

The blocking check has a budget of 30 seconds. Anything that cannot fit runs somewhere else, such as a nightly job, and does not block a merge.

## Consequences

- Fast feedback on every push.
- Slow checks need another home, which has to be built. The Mermaid syntax check is one, planned as a nightly job.
- Every new check has to earn its seconds.

## State today

**In force, watched and not enforced.** Measured on 1 January 2027 over 53 runs, the median job took 19.5 seconds with a warm cache and 28 seconds with a cold one. See [spike 5](../spikes/05-ci-speed.md). Each run record holds its own figure. Nothing fails a run at 30 seconds: the job's only hard limit is a 2-minute timeout.
