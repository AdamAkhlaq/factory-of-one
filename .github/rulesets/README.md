# Rulesets

`main.json` is the ruleset that protects `main`, exactly as it was applied. GitHub does not read this file by itself. It is here so the rule can be reviewed in a pull request and applied again.

What it enforces:

- changes reach `main` through pull requests only, by squash merge
- the `check` status must pass, and it must come from GitHub Actions (app ID 15368)
- the branch must be up to date with `main` before it merges
- linear history, no force pushes, no deletion
- nobody can bypass it

Zero approvals are required on purpose. Every agent acts through the maintainer's GitHub account, so an approval would prove nothing. CI is the gate.

To apply it again, a repo admin can import the file under **Settings → Rules → Rulesets → New ruleset → Import a ruleset**, or send it to `POST /repos/AdamAkhlaq/factory-of-one/rulesets`.

Changing the ruleset is the maintainer's decision. Change this file in the same pull request.
