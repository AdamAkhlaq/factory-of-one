# Releasing

**This is a proposal. Nothing on this page is built, and nothing has been released.** The developer approves it, changes it or rejects it. Building it is separate, high-risk work, planned for the end of stage 1.

It fills in section 9 of the [kickoff brief](kickoff.md) and [decision 17](decisions/0017-releases-are-versioned-and-approved.md). The choice of tool is in [decision 24](decisions/0024-release-with-go-build-and-gh.md). Claims about GitHub and Go link to their docs. Only what is marked **tried** was run.

## What a version promises

- **Numbers.** [Semantic versioning](https://semver.org/). Versions stay at `v0.x` until a second project has used the factory. Before `v1.0.0`, anything may change between minor versions, and the changelog says what did.
- **What it covers.** The `facto` binary, the templates and the config format, released together under one number. There are no templates and no config format yet.
- **A project pins to one version** and moves when it chooses to, with `facto update` (planned).

## When

`main` can always be released, but a release is a decision. Merging never starts one. The first is `v0.1.0`, at the end of stage 1.

## How a release is made

```mermaid
flowchart TD
    pr["Agent opens a release PR:<br/>version and notes in the changelog"]:::planned --> merge["Developer merges it"]:::planned
    merge --> start["Developer starts the<br/>release workflow"]:::planned
    start --> check["Check job: version is new,<br/>full checks on this commit"]:::planned
    check --> build["Build job: four binaries<br/>and their checksums"]:::planned
    build --> wait{"Developer approves<br/>in GitHub"}:::planned
    wait -- no --> stop["Nothing is published"]:::planned
    wait -- yes --> publish["Publish job: draft,<br/>upload, publish"]:::planned
    publish --> verify["Verify job: install it<br/>and ask its version"]:::planned
    classDef planned stroke-dasharray: 5 5
```

Everything in the diagram is planned.

### 1. The release pull request

An agent prepares it. It changes one file, `CHANGELOG.md`: the "Unreleased" section becomes `## v0.1.0`, with the date. The notes are in plain English, written from the titles of the merged pull requests, and answer three questions: what changed, what could break, and how to upgrade.

It is high risk, like every release, so the developer merges it. No other file holds a version number.

### 2. The workflow

The developer opens the Actions tab and clicks **Run workflow**. Only a run on `main` can go on. It has no field to type a version in: it reads the newest version heading in `CHANGELOG.md`, so what is released is what was reviewed.

| Job | What it does | Permissions |
| --- | --- | --- |
| Check | Stops if the version is not new, or is not valid. Runs `make check` and the slow checks on this commit | `contents: read` |
| Build | Builds for macOS and Linux, each for `amd64` and `arm64`. Writes `checksums.txt`. Runs the Linux one and compares its version | `contents: read` |
| Publish | Waits for the developer's approval. Makes a draft release, uploads the files, compares them with the checksums, then publishes | `contents: write` |
| Verify | Runs `go install` with the new version on a clean machine, and asks it for its version | none |

- **Only the publish job can write,** and it runs no code from the repo. It only handles files that the build job made.
- **Why `contents: write`:** GitHub needs it to make a release and its tag. No other permission is given, and there is no stored secret.
- **Nothing is public until the last step of publish.** The tag is made when the draft is published.
- Two releases cannot run at the same time.

### 3. The approval

The publish job belongs to a GitHub environment called `release`. GitHub [holds such a job until a named reviewer approves it](https://docs.github.com/en/actions/reference/workflows-and-actions/deployments-and-environments#required-reviewers), which is free for public repos. The reviewer is the developer, and only `main` may use the environment.

**One doubt has to be settled first.** Agents act as the developer's account. GitHub also [takes this approval through its API](https://docs.github.com/en/rest/actions/workflow-runs#review-pending-deployments-for-a-workflow-run). If a cloud session can reach that, an agent could approve a release. Sessions of ours were refused on other Actions requests, but this one was not tried. If it turns out to be open, the approval is a promise and not a gate.

## What ships

- A tag and a GitHub release, with the notes from the changelog.
- Four binaries and `checksums.txt`.
- The Go module, so that `go install github.com/AdamAkhlaq/factory-of-one/cmd/facto@v0.1.0` works. Nothing has to be uploaded for that. Go reads the tag.

**Tried:** all four binaries were built on one Linux machine, in a scratch folder, with plain `go build`. Each is about 2.4 MB. One was built twice and came out the same, byte for byte.

The macOS binaries would not be signed by Apple. macOS may refuse to open one that was downloaded with a browser. `go install` avoids that, because it builds on the user's own machine. Signing needs a paid Apple account and is not planned.

## How `facto` knows its version

Today it always says `dev`. The plan is to read the version that Go puts in the binary. Since Go 1.24, [`go build` sets it from the tag or the commit](https://go.dev/doc/go1.24#go-command), and a program can [read it back](https://pkg.go.dev/runtime/debug#ReadBuildInfo).

| How it was built | What it would say |
| --- | --- |
| A released binary | `facto v0.1.0` |
| `go install …@v0.1.0` | `facto v0.1.0` |
| A build from a commit between releases | The commit, in Go's own format |
| No version in the binary | `facto dev` |

**Tried:** the binary built from `main` holds `v0.0.0-20270101142312-b29018aeaf65`, which is the commit's time and id. The repo has no tag, so a tagged build was not tried.

The workflow sets the tag on its own copy of the repo before it builds, so that Go sees it. That copy is thrown away. This is why no version has to be written in the code, and why the two ways to install cannot disagree.

## Checks first

The brief says that the slow nightly checks must pass on the exact commit that is released. There are no nightly checks yet. When they exist, the check job runs the same command itself and does not look up last night's result, because that may be for another commit. From stage 4, it also replays past tickets and compares the results with the previous version.

## If something goes wrong

**A step fails halfway:**

| It fails in | What exists | What to do |
| --- | --- | --- |
| Check or build | Nothing | Fix it through a normal pull request and start again |
| The approval is refused | Nothing | Nothing |
| Publish, before the last step | A draft that only people with write access can see | Delete the draft and start again with the same version |
| Verify | A published release that may be broken | Treat it as a bad release |

**A bad release:** fix it with a new patch version, such as `v0.1.1`. Say so at the top of the old release's notes. Never move or delete a tag, because [Go's module proxy keeps the first copy it saw](https://proxy.golang.org/) and projects are pinned to it. Projects can stay on the version before. A tag ruleset on GitHub enforces this.

## Metrics

For each release, `scripts/build-metrics` will record the pull requests in it, the time since the last one, and any fix release that followed. All three can be read from the tags and the merged pull requests, so nobody has to write them down.

## What the developer has to decide

1. **Approve this plan?** And the tool in [decision 24](decisions/0024-release-with-go-build-and-gh.md)?
2. **Is one approval enough?** In this plan the developer acts three times: merge, start, approve. The last one is the gate that GitHub enforces. Merging could start the workflow, which would save one step. The brief says that merging must not trigger a release, so that is not proposed.
3. **Is it fine that macOS binaries are not signed?**

Settings to change, if it is approved:

- Make an environment called `release`, with the developer as the required reviewer and `main` as the only branch. Switch off the setting that lets administrators skip the rules.
- Add a ruleset for tags that start with `v`: no updates and no deletions.

## To test first, when it is built

- Can a cloud session approve the waiting job, or start the workflow?
- Does a draft really make no tag until it is published?
- Does `facto version` say the same in a released binary and after `go install`?
- Does the tag ruleset still let the workflow make a new tag?

Use a version such as `v0.0.1` for the rehearsal, and expect it to stay public for good.
