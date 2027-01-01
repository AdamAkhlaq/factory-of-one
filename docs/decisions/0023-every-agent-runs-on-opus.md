# 23. Every agent runs on Opus 5.6

Every agent that works on this repo runs on Opus 5.6 at `high` effort. Until 1 January 2027 it was Fable 5.2 at `high` effort.

## Status

Decided by the developer on 1 January 2027, in the session chat. It changes section 4 of the [kickoff brief](../kickoff.md).

## Context

The brief set one model and one effort level for every agent that builds this repo. The model was Fable 5.2. During stage 0, after pull request 25, the developer told the coordinator to continue "using opus 5.6 high effort only". The developer gave no reason, so none is recorded here.

## Decision

The coordinator, the builder, the test writer and both reviewers run on `claude-opus-5-6` at `high` effort. The rest of the policy stays: nobody switches to another model or a lower effort to save usage.

This covers the agents that build this repo. Section 14 of the brief also names Fable 5.2, in the draft `facto.yaml`. That is not decided here. It is settled when that file is built.

## Consequences

- Figures from before and after the change come from two models. Cost, time and review findings should not be compared as if nothing had changed.
- The design says that a model changes only when a test shows that the change helps. No test was run here. This was the developer's choice.
- The running session switched at once, before the files said so. The switch came in the middle of pull request 29: its first two commits were made on Fable 5.2 and its last two on Opus 5.6.

## State today

**In force.** The four agent files name the model and the effort, and a test holds them. A running session does not load those files, so a subagent started without one is given the alias `opus` and `high` effort by hand. Each run record says which model was used, or "unknown".
