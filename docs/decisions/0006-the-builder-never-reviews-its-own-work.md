# 6. The builder never checks or reviews its own work

Whoever writes a change does not write its acceptance tests and does not review it.

## Status

Accepted. It is row 6 of section 10 of the [kickoff brief](../kickoff.md).

## Context

Agents miss their own mistakes, in the same way people do. A builder that writes its own tests tests what it built, not what was asked. A builder that reviews its own work agrees with itself.

## Decision

Three jobs are kept apart. A test writer writes the acceptance tests from the issue before the code exists. A builder makes them pass. Two reviewers, who never see the builder's reasoning, check the result.

## Consequences

- Each change costs more: one test writer and up to four reviewer runs on top of the build.
- The issue has to be good enough to write tests from, which shows up gaps early.
- Separation is only as real as the context each agent starts with.

## State today

**In force by hand.** The test writer and both reviewers are separate subagents with a fresh context, following the files in `.claude/agents/`. The limits are known and listed under "Roles" in [process.md](../process.md): the reviewers are subagents of the session that built the change, not separate sessions, and they have a shell. The coordinator may also act as builder, and has done so for every pull request so far. CI is the one gate an agent cannot fake, but it is not fully independent either: it runs the pull request's own copy of the workflow and of `scripts/check`, and agents write both.
