# 4. Agents run in Claude Code cloud sessions

The agents run in Claude Code cloud sessions, not on the developer's own machine.

## Status

Accepted. It is row 4 of section 10 of the [kickoff brief](../kickoff.md).

## Context

A solo developer cannot keep a machine switched on for agents to work on, and should be able to start and follow work from a phone.

## Decision

The coordinator and the agents it starts run in Claude Code cloud sessions.

## Consequences

- No machine has to stay on.
- A cloud session has limits that shape the design. It cannot change repo settings or push tags, and `gh pr` and `gh issue` are blocked, so agents use the REST API.
- Every agent acts on GitHub through the developer's account, so GitHub cannot tell them apart. Each comment starts with the role that wrote it.
- Environment variables in a cloud environment can be read by anyone who uses it, so no secret goes there.

## State today

**In force.** This repo is built from a cloud session. The test writer and the reviewers are subagents of that session, each with a fresh context.
