# 16. The build is measured in public, from the first pull request

Every pull request records what it cost and how it went, and the records are public.

## Status

Accepted. It is row 16 of section 10 of the [kickoff brief](../kickoff.md).

## Context

The factory claims that a measured process improves. That claim needs data from the start, and the data is also worth writing about.

## Decision

From the first pull request, each one records its agents, models, effort, tokens, time, review results and stops. The numbers are published in the repo.

## Consequences

- Shows whether the process works, with real figures.
- Costs are public, including the embarrassing ones.
- A value that cannot be confirmed is recorded as unknown, never guessed.

## State today

**In force by hand.** Every pull request description ends with a run record, written by the coordinator. `scripts/build-metrics`, which will turn the records into `docs/metrics.md`, is planned for later in stage 0. `facto log` and `facto report` are planned for stage 1.
