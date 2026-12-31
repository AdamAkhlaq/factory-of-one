# 21. Both size rules are removed

A pull request has no size limit, and size alone does not make a change high risk.

## Status

Decided by the developer on 30 and 31 December 2026. It changes sections 3, 5 and 14 of the [kickoff brief](../kickoff.md).

## Context

The brief had two rules about size: "under 400 changed lines, or split it", and "more than 400 lines" as a reason for high risk. The first pull request passed 400 lines on its acceptance tests alone, before any code was written. The developer said in the session chat that the rule was already causing problems.

## Decision

Both rules are removed, along with `max_changed_lines` in the draft config. "One purpose per pull request" still stands. A reviewer or the coordinator may still raise the risk of a change.

## Consequences

- Tests-first work is not split for the sake of a number.
- A large change that touches only low-risk paths counts as low risk. Once automatic merging exists, such a change could merge without the developer.
- Nothing but "one purpose" now limits how much a reviewer is asked to read.

## State today

**In force.** [process.md](../process.md) holds the risk rules without a size rule, and records the difference from the brief. `docs/kickoff.md` is unchanged.
