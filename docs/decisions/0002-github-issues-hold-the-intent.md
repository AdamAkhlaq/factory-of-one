# 2. GitHub Issues hold the intent

Every piece of work starts as a GitHub issue that says what is wanted and how to tell when it is done.

## Status

Accepted. It is row 2 of section 10 of the [kickoff brief](../kickoff.md).

## Context

The factory needs one place where the developer states what they want, in a form an agent can read and a script can find. The developer already uses GitHub Issues, and can open one from a phone.

## Decision

Intent lives in a GitHub issue: the problem, the outcome wanted, the acceptance criteria, what is out of scope and a first guess at risk. No new tool is added for it.

## Consequences

- Nothing new to install, host or learn.
- Issues are easy to automate through the GitHub API.
- An issue can be edited at any time, and on a public repo anyone can comment. [Decision 3](0003-the-approved-spec-is-saved-in-the-repo.md) and the rule on spec comments in [process.md](../process.md) deal with that.

## State today

**In force.** Every change in this repo starts as an issue that follows the headings of the "Intent" issue form. Agents open issues through the API, which does not use the form, so nothing enforces the headings. Blank issues are turned off on the web page only.
