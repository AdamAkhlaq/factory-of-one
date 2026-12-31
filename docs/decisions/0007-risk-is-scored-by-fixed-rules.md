# 7. Risk is scored by fixed rules

A change is low or high risk because of fixed rules about what it touches. An agent may raise the level, never lower it.

## Status

Accepted. It is row 7 of section 10 of the [kickoff brief](../kickoff.md).

## Context

The developer's attention is the scarce thing. It should go to the changes that could do harm, and those have to be picked by something an agent cannot argue with.

## Decision

The rules are a fixed list. An agent that thinks a change is riskier than the rules say may raise it. No agent may lower it. Changing the rules is itself high risk.

## Consequences

- An agent cannot talk its way past a gate.
- The rules are blunt. A harmless change to a protected file still stops for the developer.
- The list needs care: a path left off it is a path nobody is asked about.

## State today

**In force by hand.** The rules are under "Risk rules" in [process.md](../process.md), and a test holds a copy of the two path lists. Changing the lists means changing the test, and both files are on protected paths, so that change is high risk. The coordinator and the reviewers apply them. `facto risk`, which will score a change in code, is planned for stage 2.
