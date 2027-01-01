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

The developer opens the Actions tab and clicks **Run workflow**. Only a run on `main` can go on. It has no field to type a version in: it reads the newest version heading in `CHANGELOG.md`, so the version and the notes are the ones that were reviewed.

| Job | What it does | Permissions |
| --- | --- | --- |
| Check | Stops if the version is not new or not valid, or if "Unreleased" holds anything, because that would ship without being in the notes. Runs `make check` and the slow checks on this commit | `contents: read`, to fetch the code |
| Build | Builds for macOS and Linux, each for `amd64` and `arm64`. Writes `checksums.txt`. Runs the Linux one, and reads the version inside all four | `contents: read`, to fetch the code |
| Publish | Waits for the developer's approval. Makes a draft release, uploads the files, compares them with the checksums, then publishes | `contents: read`. It writes with the release key, explained below |
| Verify | On a clean machine, checks that the tag is on the commit that was checked, compares a downloaded binary with its checksum, runs `go install`, and asks both for their version | None. The module is public |

- **Only the publish job can write,** and it runs no script from the repo. Its steps are written out in the workflow file. Files come to it from the build job through GitHub's own upload and download actions.
- **The tag goes on the commit that was checked.** The publish job names that commit. Without a name, GitHub [puts the tag on the newest commit of the default branch](https://docs.github.com/en/rest/releases/releases#create-a-release), which may have moved while the job waited for approval.
- **Nothing should be public until the last step of publish.** GitHub [shows drafts only to people with push access](https://docs.github.com/en/rest/releases/releases#list-releases). That a draft makes no tag until it is published is not confirmed, and it is on the list to test.
- Two releases cannot run at the same time.

### 3. The approval

The publish job belongs to a GitHub environment called `release`. GitHub [holds such a job until a named reviewer approves it](https://docs.github.com/en/actions/reference/workflows-and-actions/deployments-and-environments#required-reviewers), which is free for public repos. The reviewer is the developer, and only `main` may use the environment.

**On its own, that stops mistakes but not an agent.** Our agents can push a branch. A workflow on that branch can [give itself permission to write](https://docs.github.com/en/actions/reference/workflows-and-actions/workflow-syntax#permissions), leave out the environment, and publish a release without any approval. Review of this page found this. Nobody ran it, because it would publish something.

So the power to make a version has to be locked behind the approval:

1. A tag ruleset says that [only a named app may make a tag](https://docs.github.com/en/repositories/configuring-branches-and-merges-in-your-repository/managing-rulesets/available-rules-for-rulesets#restrict-creations). Nobody else can, and that includes the developer and every other workflow. The rule covers **every** tag, not only those that start with `v`. Go also takes a tag such as `cmd/facto/v0.1.0` as a version, and prefers it. Review of this page proved that on a local copy.
2. The app is a small, private GitHub App that the developer owns. It is installed on this repo only, and may only write contents.
3. Its key is a secret of the `release` environment. GitHub [gives such a secret to a job only after the approval](https://docs.github.com/en/actions/reference/workflows-and-actions/deployments-and-environments#environment-secrets).

This is the **recommended** way. It costs one stored key and about ten minutes of settings. The simpler way is to leave out the app and accept that the approval is a promise.

**One doubt is left in both.** Agents act as the developer's account, and GitHub also [takes this approval through its API](https://docs.github.com/en/rest/actions/workflow-runs#review-pending-deployments-for-a-workflow-run). On 1 January 2027 a session of ours was refused when it asked for the repo's Actions variables, but this request was not tried. If a session can reach it, an agent could approve a release. That has to be tested before the first one.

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

The workflow sets the tag on its own copy of the repo before it builds, so that Go sees it. That copy is thrown away. This is why no version has to be written in the code.

The binaries and the checksums have to be written outside the repo's folder, or into the ignored `dist/`. A new file anywhere else makes Go add `+dirty` to the version. The reviewer of this page proved it. The build job compares the version for this reason, and the verify job compares the installed one.

## Checks first

The brief says that the slow nightly checks must pass on the exact commit that is released. There are no nightly checks yet. When they exist, the check job runs the same command itself and does not look up last night's result, because that may be for another commit. From stage 4, it also replays past tickets and compares the results with the previous version.

## If something goes wrong

**A step fails halfway:**

| It fails in | What exists | What to do |
| --- | --- | --- |
| Check or build | Nothing | Fix it through a normal pull request and start again |
| The approval is refused | Nothing | Nothing |
| Publish, before the last step | A draft that only people with push access can see | Delete the draft and start again with the same version |
| Verify | A published release that may be broken | Treat it as a bad release |

**A bad release:** fix it with a new patch version, such as `v0.1.1`. Say so at the top of the old release's notes. Never move or delete a tag, because projects are pinned to it. Go also [keeps the checksum of every version it has seen](https://proxy.golang.org/), so a moved tag would fail for the people who install it. Projects can stay on the version before. The tag ruleset would enforce this. GitHub's immutable releases would do the same for the files, so that nobody can swap a binary after it is published. Neither is switched on yet.

## Metrics

For each release, `scripts/build-metrics` will record the pull requests in it, the time since the last one, and any fix release that followed. All three can be read from the tags and the merged pull requests, so nobody has to write them down.

## What the developer has to decide

1. **Approve this plan?** And the tool in [decision 24](decisions/0024-release-with-go-build-and-gh.md)?
2. **Is one approval enough?** In this plan the developer acts three times: merge, start, approve. The last one is the gate. Merging could start the workflow, which would save one step. The brief says that merging must not trigger a release, so that is not proposed.
3. **Use the GitHub App, or the simpler way?** The app makes the approval a real gate. The simpler way trusts the agents.
4. **Is it fine that macOS binaries are not signed?**

Settings to change, if it is approved:

- Make an environment called `release`, with the developer as the required reviewer and `main` as the only branch. Switch off the setting that lets administrators skip the rules. Leave "Prevent self-review" off. The developer starts the release too, so with it on nobody could approve.
- Make the GitHub App, install it on this repo, and store its key in the `release` environment. Never put the key in a cloud session.
- Add a ruleset for all tags, whatever their name: no creations, updates or deletions. The app may bypass it, and nobody else.
- Switch on immutable releases.

## To test first, when it is built

- Can a cloud session approve the waiting job, or start the workflow?
- Does a draft really make no tag until it is published?
- Does `facto version` say the same in a released binary and after `go install`?
- Can the app make a tag, and is every other workflow refused? Try `cmd/facto/v0.0.1` as well as `v0.0.1`.
- Can an app be allowed to bypass "no creations" alone? If a bypass covers the whole ruleset, use two rulesets, so that not even the app can move or delete a tag.

Use a version such as `v0.0.1` for the rehearsal, and expect it to stay public for good.
