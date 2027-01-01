# factory-of-one

A software factory for solo developers. AI agents plan, build, test and review. The developer sets the intent and approves what is risky. Every agent, skill and model is measured.

## Status

Stage 0 sets up the repo and proves the risky assumptions. Its pull requests are merged, and a few pieces of the brief are not built. The [stage 0 report](docs/reports/stage-0.md) lists them, and the developer now decides whether the stage is finished. Nothing is released. [docs/roadmap.md](docs/roadmap.md) says what is done and what is next.

What exists today:

- one command, `facto version`
- one check command, `make check`, which CI runs on every pull request

Everything else in the design is planned, not built. [docs/architecture.md](docs/architecture.md) shows how the system fits together, with diagrams that mark what exists and what is planned. The original design is in the [kickoff brief](docs/kickoff.md).

[docs/README.md](docs/README.md) is the index of all the docs.

## Try it

You need Go 1.26 or newer.

```sh
go run ./cmd/facto version
```

This prints `facto dev`.

## Check a change

```sh
make check
```

This runs the rules for every pull request, the format check, `go vet`, the tests and the build, and prints how long each step took. The rules step fails on a broken relative link, a stray top-level file and the like. [docs/process.md](docs/process.md#rules-for-every-pull-request) lists the rules.

There is a docs-only fast path. When every changed file is under `docs/` or is a top-level `.md` file, and none is a Go file, the check skips format, vet and build. The rules and the tests always run.

The check compares your work with `origin/main`. To compare with another commit, set `CHECK_BASE`:

```sh
CHECK_BASE=<commit> make check
```

## Contributing and security

See the [contributing guide](CONTRIBUTING.md). To report a vulnerability, follow the [security policy](SECURITY.md).

## Licence

[MIT](LICENSE)
