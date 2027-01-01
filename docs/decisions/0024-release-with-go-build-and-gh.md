# 24. Release with plain `go build` and the `gh` command

Releases would be built with `go build` and published with GitHub's own `gh` command, and no release tool.

## Status

**Proposed** on 1 January 2027. Not approved and not built. It belongs with the plan in [releasing.md](../releasing.md).

## Context

A release has four binaries, a file of checksums, notes and a tag. The job that publishes has write access to the repo, so whatever runs in it has to be trusted. The repo has no dependencies today.

## The options

| | `go build` and `gh` | [GoReleaser](https://goreleaser.com/) | [release-please](https://github.com/googleapis/release-please) |
| --- | --- | --- | --- |
| What it does | A short script of ours builds. A few lines in the workflow publish | Builds, packs and publishes, from a config file | Writes the release pull request, the changelog and the tag. It does not build |
| New things to trust in the job that can write | Only what GitHub makes: `gh`, and its actions for passing files between jobs and for signing in as the app | A third-party program | A third-party action |
| Notes in plain English | Written by an agent, reviewed by the developer | Taken from a file we write, or from commit titles | Made from commit titles |
| Code of ours to look after | The script, perhaps 40 lines | A config file | A config file, and still a build script |
| Homebrew, Linux packages, signing | We would have to write each one | Built in | No |

## Decision

Use `go build` and `gh`. The release is small enough that a tool would add more to trust than it takes away.

release-please solves a different problem. It writes the changelog from commit titles, and the brief asks for notes in plain English.

## Consequences

- No dependency in the code, and no third-party code with write access. GitHub's own actions have to be pinned and kept up to date, as in `ci.yml`.
- The script needs its own tests.
- Each new kind of package is work for us.

Look at this again when the factory has to ship through Homebrew or a Linux package manager, or for Windows. GoReleaser is then the likely choice.

## State today

**Proposed.** There is no release script and no release workflow.
