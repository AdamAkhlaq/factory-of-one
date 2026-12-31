# 12. This repo is built by the factory's own rules, from the first pull request

The factory is built using the process it will later automate, starting with the first pull request.

## Status

Accepted. It is row 12 of section 10 of the [kickoff brief](../kickoff.md).

## Context

A process designed on paper is untested. The quickest test available is to use it on real work, and the factory's own repo is real work that has to happen anyway.

## Decision

Every change to this repo goes through the factory's flow: issue, plan, gates, tests first, build, checks, two reviews and a run record. Where a script does not exist yet, an agent follows the step by hand.

## Consequences

- Rules that do not work are found early, and at the factory's own cost.
- Early pull requests are slow and expensive, because every step is done by hand.
- The process changes while it is in use, so [process.md](../process.md) has to say where it now differs from the brief.

## State today

**In force.** Every pull request so far has followed the flow. It has already changed the rules: the size limits were removed after the first pull request passed them on tests alone, as [decision 21](0021-size-rules-removed.md) records.
