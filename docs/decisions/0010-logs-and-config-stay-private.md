# 10. Logs and project config stay private, the engine is public

The engine of the factory is open source. The run logs and the config of a project that uses it stay in that project.

## Status

Accepted. It is row 10 of section 10 of the [kickoff brief](../kickoff.md).

## Context

The factory is open source, but some of the projects that will use it are not. Their logs name files, tickets and costs that must not leak into a public repo.

## Decision

The public repo holds the engine, the agent and skill files and the sample tests. A project's logs and config never leave the project. Only improvements the developer has approved flow back to the factory.

## Consequences

- Nothing private can reach the public repo by default.
- The factory cannot learn from a private project's runs unless someone carries a finding across by hand.
- This repo is the one exception, by the developer's choice. [Decision 16](0016-the-build-is-measured-in-public.md) gives the reason.

## State today

**Planned for projects.** No other project uses the factory, and nothing writes a private log yet. For this repo, the developer chose the opposite on purpose: its run records, with model, effort, token and cost figures, are public in each pull request description.
