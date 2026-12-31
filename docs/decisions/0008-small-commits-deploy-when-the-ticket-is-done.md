# 8. Small commits, deploy when the whole ticket is done

Work is committed in small steps, and deployed only once the whole ticket is complete.

## Status

Accepted. It is row 8 of section 10 of the [kickoff brief](../kickoff.md).

## Context

Small commits are easier to review and to undo. But a half-finished ticket should not reach users just because one commit of it merged.

## Decision

Committing and deploying are separate decisions. Commits are small. A deploy happens when every part of the ticket is done, and it rolls back if it fails.

## Consequences

- Each step is small enough to review.
- Deployment needs its own trigger and its own rollback, apart from merging.

## State today

**In force for commits, planned for deploys.** Branches here are built in small commits. Each pull request is squash-merged, so `main` gets one commit per pull request. Nothing is deployed from this repo. Deployment and rollback are planned for stage 3.
