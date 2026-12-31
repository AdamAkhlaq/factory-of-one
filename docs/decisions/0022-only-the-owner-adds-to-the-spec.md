# 22. Only the repo owner's account can add to the spec

A comment on an issue is part of the spec only if the repo owner's account posted it and its first line marks it as a plan or an amendment.

## Status

Proposed by the coordinator on 31 December 2026, after Reviewer B showed the gap in the review of pull request 8. The developer accepted it the same day, by telling the coordinator in the session chat to merge that pull request. It narrows "the spec" in section 13 of the [kickoff brief](../kickoff.md).

## Context

The spec for a change is the issue body plus the coordinator's plan and any amendment, which are comments on the issue. The repo is public, so anyone with a GitHub account can comment. A reviewer showed that a comment written in the right shape by an outsider would have been read as part of the spec.

## Decision

A comment counts only if the owner's account posted it and its first line starts with the coordinator's plan or amendment marker. One command prints those comments and nothing else, and every agent uses it.

## Consequences

- An outsider cannot change what agents build by commenting on an issue, as long as every agent uses the command.
- It does not tell one agent from another, because every agent posts through the owner's account.
- Comments on pull requests have no such check yet.

## State today

**In force by instruction.** The rule and the command are in [process.md](../process.md), and each agent file points to them. The command is a filter that agents are told to run. No script enforces it, and no test proves it.
