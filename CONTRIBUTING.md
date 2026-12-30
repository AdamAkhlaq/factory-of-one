# Contributing

This repo is built by its own rules. Every change follows the same flow, whoever makes it.

## The short version

1. **Open an issue first.** Use the "Intent" form. Say what the problem is, what outcome you want and how to tell it is done.
2. **One branch per issue,** named `<type>/<issue>-<short-name>`, for example `fix/12-version-flag`.
3. **Run `make check` before you push.** CI runs the same command.
4. **Open a pull request** with a [Conventional Commits](https://www.conventionalcommits.org/) title, such as `fix: print the version to standard output`. Fill in the template and link the issue with `Closes #n`.
5. **Update the docs and the changelog** in the same pull request as the change.

Pull requests are squash merged, so the title becomes the commit message.

## The rules in full

The flow, the roles, the review rules and the risk rules are in section 3 of the [kickoff brief](docs/kickoff.md). The rules for every pull request are in section 5.

## Pull requests from forks

They are welcome. They never merge automatically and never run with secrets. A maintainer approves the CI run before it starts.

## Security

Do not open a public issue for a vulnerability. See the [security policy](SECURITY.md).
