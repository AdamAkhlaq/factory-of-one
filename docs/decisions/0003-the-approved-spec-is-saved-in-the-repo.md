# 3. The approved spec is saved in the repo

Once a plan is approved, the spec the work is built against is saved in the repo, so it cannot change under the builder.

## Status

Accepted. It is row 3 of section 10 of the [kickoff brief](../kickoff.md).

## Context

An issue can be edited halfway through a job. If the builder, the test writer and the reviewers each read the issue at a different time, they may be working to different specs without knowing it.

## Decision

The approved spec is copied into the repo. Agents build and review against that copy. The brief does not say exactly when the copy is made.

## Consequences

- The spec that was approved is the spec that is built, and the history shows it.
- The copy has to be made by a script, or it becomes one more thing to forget.

## State today

**Planned.** Nothing saves the spec in the repo yet. Today the spec is the issue body plus the coordinator's plan and amendment comments. Two rules stand in for the missing copy: the issue body is never edited after building begins, and a comment counts as spec only if the repo owner's account posted it. Both are in [process.md](../process.md).
