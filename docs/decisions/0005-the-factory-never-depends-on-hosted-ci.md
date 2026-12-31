# 5. The factory never depends on hosted CI

The factory must work in a repo with no hosted CI at all. Hosted CI is used where it is free, and never required.

## Status

Accepted. It is row 5 of section 10 of the [kickoff brief](../kickoff.md).

## Context

Some projects that will use the factory are private. Hosted CI minutes cost money there, and a factory that needs them would not be usable.

## Decision

A project's checks are one command that runs anywhere. Hosted CI may run that command, but nothing in the factory depends on it being there.

## Consequences

- The check has to be fast and self-contained, because it will also run inside an agent's session.
- In a private project, something other than hosted CI has to record that a commit passed. The brief's design is a fresh session that runs the checks and marks the commit. [Spike 1](../spikes/01-commit-status.md) found that a cloud session cannot post a commit status, so that part of the design has to change. Nothing has been chosen in its place.
- [Decision 13](0013-one-check-command-run-in-two-places.md) says where the one command runs.

## State today

**In force for the command, planned for the rest.** `make check` is one command with no dependence on GitHub Actions. This repo is public, so Actions runs it for free on every pull request, and the ruleset on `main` requires that run. So this repo does depend on hosted CI today, by choice. Running the check in a separate cloud session and recording the result, for private projects, is planned.
