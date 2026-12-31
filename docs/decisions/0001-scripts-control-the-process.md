# 1. Scripts control the process, agents do the thinking

Scripts decide whether work may move forward. Agents plan, write and review, but they do not decide whether a gate has been passed.

## Status

Accepted. It is row 1 of section 10 of the [kickoff brief](../kickoff.md).

## Context

A factory that trusts an agent to follow its own process has no process. An agent can be wrong, can be talked round by text in an issue, and can report work as done when it is not. The developer does not read most of the code, so something other than an agent's word has to hold the line.

## Decision

Every gate is code. A script runs the checks, scores the risk, counts the review rounds and refuses a merge that has not passed. An agent can do the thinking inside a step, but it cannot skip the step.

## Consequences

- A rule is worth more as a check than as a sentence in a prompt. `CLAUDE.md` holds only what cannot be a check.
- Each gate has to be built and tested before it can be relied on, which is slower than writing an instruction.
- Where a gate is not code yet, it is only as strong as the agent following it.

## State today

**Partly in force.** `make check`, the rules in `scripts/repocheck` and the ruleset on `main` are code, and an agent cannot merge without a passing check. The flow, the two gates and the risk score are still run by hand by the coordinator, following [process.md](../process.md). The commands that will enforce them, such as `facto risk` and `facto merge`, are planned.
