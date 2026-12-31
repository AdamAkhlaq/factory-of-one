# 19. Go, with the standard library first

The factory is written in Go, and uses the standard library before any dependency.

## Status

Accepted by the developer on 30 December 2026. It settles open question 1 in section 19 of the [kickoff brief](../kickoff.md).

## Context

The brief suggested Go and left it as an open question. Its reasons were that Go builds to a single file and is already in the cloud image. The developer is still learning Go. The brief also says "standard library first", and gives no reason for it.

## Decision

Go is the language for `facto` and for the repo's own helpers, including `scripts/build-metrics`. The standard library comes first. Every dependency needs a line in a decision record.

## Consequences

- One binary to ship, and nothing to install in a cloud session.
- Some things take more code without a library. The workflow tests read YAML by hand for this reason.
- Pull requests explain the Go they add, because the developer is learning it.

## State today

**In force, with one exception.** `scripts/check`, which `make check` runs, is a Bash script. The module has no dependencies, so there is no `go.sum`. Adding or changing a dependency is a high-risk change under the risk rules.
