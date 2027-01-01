# Changelog

What changed in each version. The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and versions follow [Semantic Versioning](https://semver.org/).

## Unreleased

### Added

- `facto version`, which prints the version of facto.
- `make check`, the one check command: format, `go vet`, tests and build.
- A CI workflow that runs `make check` on every pull request and on every push to `main`.
- The MIT licence.
- A contributing guide, a security policy and this changelog.
- `CODEOWNERS`, `.gitignore` and `.editorconfig`.
- A pull request template, an "Intent" issue form and weekly, grouped dependency updates.
- The ruleset that protects `main`, recorded in `.github/rulesets/main.json`.
- The process this repo is built by: `CLAUDE.md`, agent definitions for the test writer, the builder and both reviewers, and `docs/process.md`.
- The `yap` skill, copied unchanged, with a test that fails if the copy is edited.
- Checks in `make check` for the rules that every pull request must follow: the title, the branch name, the issue link, relative links, to-do notes without an issue, binaries, top-level files and session links.
- `docs/architecture.md`: how the system works, in seven diagrams that mark what is built and what is planned.
- `docs/decisions/`: a record for each of the 18 decisions in the brief and for five made since, each with its state today. A sixth, on release tools, is a proposal.
- `docs/releasing.md`: a proposal for how versions are cut. Nothing in it is built.
- `docs/roadmap.md` and `docs/README.md`: what is done and what is next, and an index of the docs.
- `scripts/build-metrics`, a program that collects numbers about how this repo is built, and `docs/metrics.md`, the page it builds from them.
- `docs/reports/stage-0.md`: what stage 0 built, what it showed and what should change.
- `docs/spikes/`: the write-ups for spike 1, on whether a cloud session can mark a commit as passed, spike 2, on whether subagents run on the model and effort asked for, spike 3, on what usage data a session can give, spike 4, on whether a separate session can do the review, spike 5, on how fast CI is, and spike 6, a proposal for how low-risk pull requests could merge without the developer.

### Changed

- CI saves a fresh cache on every merge to `main`, and a pull request loads the newest one. The cache was saved once and never again.
- `make check` runs every test again each time. Go could reuse an old pass for a program that had been broken since.
- Every agent that works on this repo runs on Opus 5.6 at `high` effort. It was Fable 5.2. See `docs/decisions/0023-every-agent-runs-on-opus.md`.

### Removed

- Both 400-line rules: the limit on pull request size, and size as a reason for high risk. See `docs/process.md`.
