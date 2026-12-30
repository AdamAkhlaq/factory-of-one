# factory-of-one

A software factory for solo developers. AI agents plan, build, test and review. The developer sets the intent and approves what is risky. Every agent, skill and model is measured.

## Status

Stage 0: the repo and its checks are being set up. Nothing is released.

What exists today:

- one command, `facto version`
- one check command, `make check`, which CI runs on every pull request

Everything else in the design is planned, not built. The design is in the [kickoff brief](docs/kickoff.md).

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

This runs the format check, `go vet`, the tests and the build, and prints how long each step took.

## Licence

[MIT](LICENSE)
