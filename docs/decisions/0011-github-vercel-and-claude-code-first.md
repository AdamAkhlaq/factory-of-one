# 11. GitHub, Vercel and Claude Code first, each behind a small interface

The factory supports three services to begin with, and reaches each one through a small interface, so another can be added later.

## Status

Accepted. It is row 11 of section 10 of the [kickoff brief](../kickoff.md).

## Context

The developer uses GitHub, Vercel and Claude Code today. Supporting more now would be work nobody has asked for. Tying the engine directly to these three would make a later change expensive.

## Decision

Build for GitHub, Vercel and Claude Code only. Put each behind a small interface. Do not build a second implementation of any of them until one is needed.

## Consequences

- Easy to extend later without building for it now.
- Each interface is a guess until a second service tests it.
- The interfaces add a little code that is not strictly needed for one service.

## State today

**Planned.** No such interface exists. The process here uses GitHub and Claude Code directly, through `gh api` and subagents. Vercel is not used, because nothing in this repo is deployed.
