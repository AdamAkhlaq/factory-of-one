# 13. One check command, run in two places

A project has one command that runs its checks. Here GitHub Actions runs it. In a private project a cloud session will.

## Status

Accepted. It is row 13 of section 10 of the [kickoff brief](../kickoff.md).

## Context

Public repos get hosted CI for free. Private repos do not, and [decision 5](0005-the-factory-never-depends-on-hosted-ci.md) says the factory must not need it. Two different sets of checks would drift apart.

## Decision

There is one check command. In a public repo, GitHub Actions runs it. In a private project, a fresh cloud session runs the same command and records the result.

## Consequences

- People, agents and CI all run the same command. A local run skips the rules that need a pull request, such as the title, so a pass in CI covers a little more.
- The command has to be fast and need nothing that only one of the two places has.
- The second place, the cloud session, still has to be proven. [Spike 1](../spikes/01-commit-status.md) found that such a session cannot record its result as a commit status.

## State today

**In force for the first place, planned for the second.** `make check` is the one command, and the `check` job in GitHub Actions runs it and nothing else. Running it in a separate cloud session and recording the result is not built.
