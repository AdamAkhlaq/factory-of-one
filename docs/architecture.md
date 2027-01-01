# Architecture

factory-of-one is a software factory for one developer. Agents plan, build, test and review each change, scripts decide whether the change may move forward, and every run is measured. This page shows how the parts fit together, in seven diagrams.

Most of the system is **planned, not built**. Today the repo holds the `facto version` command, the checks behind `make check`, and the process that agents follow by hand. Each diagram marks what is planned with a dashed outline or the word "planned". The rules themselves live in [process.md](process.md). This page links to them.

## The idea

The developer does not read most of the code, but must always understand the system and stay in control of it. Three things make that possible:

- **Evidence over trust.** Work moves forward because checks passed, not because an agent said it was done.
- **Attention where the risk is.** Low-risk work flows through. High-risk work stops and asks.
- **Measured improvement.** Agents, skills, models and effort levels change only when a test shows the change helps.

## 1. Context

Who and what the factory talks to. The developer gives intent and approvals. GitHub holds the issues, the code and the checks. Claude Code cloud sessions run the agents. Vercel will host previews and the live app of a project that has one.

```mermaid
flowchart LR
    dev([Developer])
    subgraph gh[GitHub]
        issues[Issues: intent and plans]
        repo[Repo: code, docs, config]
        actions[Actions: runs make check]
    end
    sessions[Claude Code cloud sessions:<br/>coordinator and agents]
    facto[facto command:<br/>only 'version' is built]:::planned
    vercel[Vercel: previews and live app<br/>planned]:::planned

    dev -->|merges| gh
    sessions -->|issues, plans, branches,<br/>pull requests, reviews| gh
    gh -->|issue text, check results| sessions
    sessions -.->|will run| facto
    facto -.->|will deploy and roll back| vercel
    dev -->|intent and approvals,<br/>in the session chat| sessions

    classDef planned stroke-dasharray: 5 5
```

What is true today:

- The developer talks to one cloud session, the coordinator, which starts the other agents as subagents.
- Every agent acts on GitHub through the developer's account. So a comment starts with the role that wrote it.
- A cloud session can open issues, push branches and open pull requests. It cannot change repo settings.
- Nothing is deployed, and no project other than this repo uses the factory.

## 2. Components

The parts inside the repo. The top row exists. The dashed boxes are the engine the later stages will build, following the layout in the [kickoff brief](kickoff.md).

```mermaid
flowchart TD
    subgraph built[Built]
        cmd[cmd/facto:<br/>entry point]
        cli[internal/cli:<br/>the 'version' command]
        check[scripts/check:<br/>the steps of make check]
        repocheck[scripts/repocheck:<br/>rules for every pull request]
        metrics[scripts/build-metrics:<br/>builds the metrics page]
        agents[.claude/agents:<br/>test writer, builder, two reviewers]
        yap[.claude/skills/yap:<br/>turns rough words into a prompt]
        ci[.github/workflows/ci.yml:<br/>one job that runs make check]
    end

    subgraph planned[Planned]
        config[internal/config:<br/>reads facto.yaml]:::planned
        risk[internal/risk:<br/>scores a change by fixed rules]:::planned
        gate[internal/gate:<br/>refuses work that has not passed]:::planned
        checks[internal/checks:<br/>runs and records a project's checks]:::planned
        log[internal/log:<br/>validates and saves run records]:::planned
        report[internal/report:<br/>sums runs by agent, model and cost]:::planned
        templates[templates:<br/>files copied into a project]:::planned
    end

    cmd --> cli
    ci --> check
    check --> repocheck
    cli -.-> config
    cli -.-> risk
    cli -.-> gate
    cli -.-> checks
    cli -.-> log
    cli -.-> report
    gate -.-> risk
    gate -.-> checks
    report -.-> log
    risk -.-> config

    classDef planned stroke-dasharray: 5 5
```

The planned commands, and the stage that builds each one:

| Command | Purpose | Stage |
| --- | --- | --- |
| `facto check` | Run the project's checks and record the result | 1 |
| `facto log` | Validate and save a run record | 1 |
| `facto report` | Summarise runs by agent, model and cost | 1 |
| `facto risk` | Score a plan or a change using the rules | 2 |
| `facto merge` | Merge only if every gate has passed | 3 |
| `facto init` | Set up a project | 4 |
| `facto update` | Open an update pull request in a project | 4 |
| `facto replay` | Rerun past tickets with a different setup | 4 |

The design rule behind the split: **scripts control the process, and agents do the thinking.** An agent must not be able to skip a gate, so the gates will be code. Today only the checks are code. The gates are still run by hand.

## 3. Ticket lifecycle

Every state a piece of work can be in, from intent to deployed, with the failure paths. A "ticket" is one issue and the pull request that closes it.

In this repo the states up to "Merged" are real, and the coordinator moves the work between them by hand. No script enforces the moves yet. "Deployed" and "Rolled back" are planned.

```mermaid
stateDiagram-v2
    [*] --> Intent
    Intent --> PlanPosted: issue written, plan posted
    PlanPosted --> WaitingForPlanApproval: high risk
    PlanPosted --> TestsFirst: low risk
    WaitingForPlanApproval --> TestsFirst: developer approves (gate 1)
    WaitingForPlanApproval --> Intent: developer asks for changes
    TestsFirst --> Building: acceptance tests written
    Building --> Checking: pushed
    Checking --> Building: a check fails
    Checking --> InReview: checks pass
    InReview --> Building: blockers in round one
    InReview --> Rescored: no open blockers
    InReview --> NeedsHuman: blockers open after round two
    InReview --> NeedsHuman: late security or data-loss finding
    Building --> NeedsHuman: two failed build attempts
    Rescored --> WaitingForMerge: gate 2
    WaitingForMerge --> Merged: developer merges
    NeedsHuman --> Building: developer decides
    NeedsHuman --> [*]: developer closes it
    Merged --> Deployed: planned
    Deployed --> RolledBack: planned, when a deploy fails
    RolledBack --> NeedsHuman: planned
    Merged --> [*]
    Deployed --> [*]
```

Notes on the diagram:

- **Tests first** is skipped for files with no behaviour, such as this page.
- **Waiting for merge** applies to every pull request today, because the developer merges them all. Automatic merging of low-risk work is planned.
- **Needs human** is a label on the pull request. It is how review is kept to two rounds.

## 4. One ticket in sequence

Who acts at each step, for a high-risk change in this repo today. The steps and their rules are in [process.md](process.md#flow).

```mermaid
sequenceDiagram
    actor Dev as Developer
    participant Co as Coordinator
    participant TW as Test writer
    participant Bu as Builder
    participant GH as GitHub
    participant CI as CI (make check)
    participant RA as Reviewer A
    participant RB as Reviewer B

    Dev->>Co: intent
    Co->>GH: issue, then plan
    Co->>Dev: gate 1, plan to approve
    Dev-->>Co: approved
    Co->>TW: issue number
    TW-->>Co: acceptance tests
    Co->>Bu: tests and issue
    Bu->>GH: branch and pull request
    GH->>CI: run on every push
    CI-->>GH: pass or fail
    par two separate reviews
        Co->>RA: issue, pull request, base, head
        RA->>GH: one review comment
    and
        Co->>RB: issue, pull request, base, head
        RB->>GH: one review comment
    end
    opt blockers in round one
        Co->>Bu: fix
        Bu->>GH: push
        Co->>RA: round two
        Co->>RB: round two
    end
    Co->>GH: gate 2 note and run record
    Co->>Dev: ready to merge
    Dev->>GH: merge
```

Two things the diagram does not show:

- Today the coordinator is also the builder. The test writer and both reviewers are always separate subagents with a fresh context.
- A reviewer reads the issue, the diff and the repo. It does not read the builder's explanation.

## 5. Risk decision

How a change becomes low or high risk. This diagram is a picture of the rules under [Risk rules](process.md#risk-rules), which are the source. Today the coordinator and the reviewers apply them by hand. `facto risk` is planned for stage 2.

```mermaid
flowchart TD
    start([A change]) --> protected{Touches a<br/>protected path?}
    protected -->|yes| high
    protected -->|no| outside{Touches a file outside<br/>the low-risk paths?}
    outside -->|yes| high
    outside -->|no| tests{Changes or removes<br/>an existing test?}
    tests -->|yes| high
    tests -->|no| deps{Adds or changes<br/>a dependency?}
    deps -->|yes| high
    deps -->|no| release{Prepares<br/>a release?}
    release -->|yes| high
    release -->|no| raised{Raised by a reviewer<br/>or the coordinator?}
    raised -->|yes| high
    raised -->|no| low

    high[/High risk:<br/>plan needs approval at gate 1,<br/>developer merges at gate 2/]
    low[/Low risk:<br/>no gate 1, and today<br/>the developer still merges/]
```

Two points about how the rules are used:

- **Risk is scored twice:** on the plan before building, and again on the real change before merging.
- **Size is not a rule.** Both size rules in the brief were removed, as [process.md](process.md#differences-from-the-brief) records.

## 6. This repo's pipeline

What happens to a pull request in this repo, from push to `main`. Everything up to the merge exists. Releases are planned.

```mermaid
flowchart TD
    push([Push to a pull request,<br/>or an edit to its title or description])
    push --> ci

    subgraph ci[CI: one job named check, running make check]
        rules[rules: title, branch, issue link,<br/>links, to-do notes, binaries,<br/>top-level files, files that instruct agents, session links]
        format[format]
        vet[vet]
        tests[tests]
        build[build]
        doctests[tests]
        rules -->|code change| format --> vet --> tests --> build
        rules -->|docs-only change:<br/>no format, vet or build| doctests
    end

    ci -->|fails| fix([Back to the builder])
    ci -->|passes| review[Two reviews, two rounds at most]
    review -->|blockers after round two| human([needs-human: the developer decides])
    review -->|no open blockers| gate2[Gate 2: risk scored again]
    gate2 --> ruleset{Ruleset on main:<br/>check passed, branch up to date,<br/>squash only}
    ruleset --> merge[Developer merges]
    merge --> main[(main)]
    main --> cimain[CI runs again on main]
    main -.-> release[Release: tag, notes, binaries<br/>planned]:::planned

    classDef planned stroke-dasharray: 5 5
```

What the numbers look like so far:

- The budget for the CI job is a median of 30 seconds. The [build metrics](metrics.md) hold the time for each pull request.
- The ruleset requires the `check` status from GitHub Actions and zero approvals. [process.md](process.md#repo-settings) says why.

## 7. Run record

What is recorded for every pull request. Today the record is a JSON block at the end of the pull request description, written by the coordinator. `facto log` and `facto report` are planned to validate, store and sum these. The fields are described under [Run record](process.md#run-record).

```mermaid
erDiagram
    RUN_RECORD ||--|| RISK : has
    RUN_RECORD ||--|{ AGENT_RUN : lists
    RUN_RECORD ||--|| REVIEW : has
    RUN_RECORD ||--o{ STOP : lists
    RUN_RECORD ||--|| CI : has
    CI ||--|{ CI_RUN : lists
    RUN_RECORD ||--|| MERGE : has
    REVIEW ||--|{ REVIEWER_ROUND : has

    RUN_RECORD {
        int record_version
        int issue
        int pr
        int stage
        string started_from
        list skills_used
        int build_attempts
        int issue_changes_after_build_began
        object changed_lines
        object cost
    }
    RISK {
        string level
        string rule
        string gate_1
        string gate_2
    }
    AGENT_RUN {
        string role
        int round
        string model_asked
        string model_used
        string effort_asked
        string effort_used
        float minutes
        int tokens
    }
    REVIEW {
        int rounds
        int backlog_issue
    }
    REVIEWER_ROUND {
        string reviewer
        int round
        int blockers
        int blockers_with_proof
        int blockers_downgraded
        int blockers_caused_by_issue_gap
        int minor
    }
    STOP {
        string about
        string why
        datetime asked_at
        datetime answered_at
    }
    CI {
        bool first_push_passed
    }
    CI_RUN {
        string commit
        int job_seconds
        int queue_seconds
    }
    MERGE {
        datetime merged_at
        string commit
        string by
    }
```

[process.md](process.md#run-record) fixes the top-level fields. The names inside each group are the ones the records have used so far. The same page lists the names that the build metrics read. No file fixes the others yet.

## Planned: a project that uses the factory

The diagrams above describe this repo. The design for a second project is in the [kickoff brief](kickoff.md), section 11: the project keeps its issues, code and config in its own repo, which may be private, and its run logs stay private. It pulls factory updates through a pull request, so this public repo never needs to know about it. None of that is built. It is stage 4.
