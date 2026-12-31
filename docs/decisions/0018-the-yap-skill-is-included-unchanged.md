# 18. The yap skill is included unchanged, and measured before it joins the factory

The developer's `yap` skill is copied into this repo as it is, and its effect is measured before it becomes part of what the factory gives to projects.

## Status

Accepted. It is row 18 of section 10 of the [kickoff brief](../kickoff.md).

## Context

The developer already uses `yap` to turn rough spoken words into a clear prompt. Nobody has checked whether it leads to better issues or fewer review blockers.

## Decision

Copy the skill unchanged. Record for every issue whether it started with `yap`, as a plain request or from the brief. Decide whether it joins the factory's templates from the numbers.

## Consequences

- The skill is tested on real work before others rely on it.
- A copy can fall behind its source. Updating it is a deliberate, high-risk change.
- It needs enough issues of each kind before the numbers mean anything.

## State today

**In force, with no data yet.** The copy is in `.claude/skills/yap/SKILL.md`, and a test compares it with a checksum in [process.md](../process.md). Every run record says how its issue started. Every issue built so far has started from the brief, so there is nothing to compare.
