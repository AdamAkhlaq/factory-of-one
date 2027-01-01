# 17. Releases are versioned, approved by the developer and cut by a workflow

A release has a version number, needs the developer's approval, and is made by a workflow, not by an agent.

## Status

Accepted. It is row 17 of section 10 of the [kickoff brief](../kickoff.md).

## Context

Projects that use the factory need to pin to a version they can trust. And a cloud session cannot push a tag, so an agent could not cut a release even if that were wanted.

## Decision

Releases are versioned. The developer approves each one. A workflow creates the tag and the release.

## Consequences

- A project can pin to a version and choose when to move.
- Releasing needs a workflow with more permissions than the current one, which is a high-risk change.
- Nothing ships without the developer.

## State today

**Planned.** There is no release, no tag and no release workflow. A release plan, [releasing.md](../releasing.md), is written as a proposal and waits for the developer's decision. The first release is planned for the end of stage 1.
