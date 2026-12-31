# 9. Projects pull factory updates through a pull request

A project that uses the factory gets a new version by opening a pull request in its own repo. The factory never pushes to a project.

## Status

Accepted. It is row 9 of section 10 of the [kickoff brief](../kickoff.md).

## Context

The factory is public and some projects using it are private. The public repo must not hold a list of private repos, or any way to reach into them.

## Decision

Updates are pulled, not pushed. A project runs a command that opens an update pull request in that project, and the change then goes through the project's own gates.

## Consequences

- The public repo never needs to know which projects use it.
- Each project chooses when to take an update, and can pin to a version.
- Projects can fall behind, and nothing in the factory will notice.

## State today

**Planned.** No other project uses the factory yet. `facto update` is planned for stage 4.
