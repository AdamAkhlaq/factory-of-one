# 15. Docs describe what exists, and planned work is labelled

The docs say what is true today. Anything not built yet is marked as planned.

## Status

Accepted. It is row 15 of section 10 of the [kickoff brief](../kickoff.md).

## Context

The developer does not read most of the code, so the docs are how they understand the system. Docs that run ahead of the code cannot be trusted, and a reader cannot tell which parts to believe.

## Decision

Docs describe what exists. Planned work is labelled as planned, in the text and on the diagrams. A pull request that changes behaviour changes the docs in the same pull request.

## Consequences

- A reader can rely on the docs without checking the code.
- Every pull request carries docs work.
- It depends on review, because a script cannot tell whether a sentence is true.

## State today

**In force by review.** Reviewer A checks the docs against the change. `make check` holds some of the docs in place: the `links` rule catches a link to a file that does not exist, and tests fail if the brief changes or if `process.md` loses a section or a path from its two lists of risk paths. No script checks whether a sentence is true.
