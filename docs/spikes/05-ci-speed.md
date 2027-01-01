# Spike 5: how fast is CI?

**The budget holds today. The median job takes 19.5 seconds with a warm cache and 28 seconds with a cold one.** The limit is a median of 30 seconds. Cold runs have almost no room left, and two of the five went over. Warm runs would drift towards cold ones as code is added, because the saved cache was never refreshed. That has been fixed since.

Run on 1 January 2027. The question comes from section 17 of the [kickoff brief](../kickoff.md), and the budget from its section 6. It was measured on 53 successful runs: every one since the rule checks were added to `make check`, on 31 December 2026.

"Warm" means that the run found a saved cache of Go's build output. "Cold" means that it found none and compiled everything.

## The result

Times are in seconds. The 95th percentile is the time that 95 in 100 runs stay within.

| | Runs | Median | 95th percentile | Worst |
| --- | --- | --- | --- | --- |
| Job time, warm | 48 | 19.5 | 24 | 29 |
| Job time, cold | 5 | 28 | 34 | 34 |
| Time in the queue, warm | 48 | 2 | 3 | 3 |
| Time in the queue, cold | 5 | 2 | 2 | 2 |

With five cold runs, the 95th percentile is simply the worst one. GitHub gives times in whole seconds.

The stretch goal in the brief is a 95th percentile under 30 seconds. Warm runs meet it. Cold runs do not.

## Where the time goes

The slowest step is `make check`. Inside it, in seconds, as medians:

| Step | Warm | Cold |
| --- | --- | --- |
| Rules | 3.0 | 7.8 |
| Format | 0.2 | 0.3 |
| Vet | 0.7 | 2.8 |
| Tests | 8.1 | 10.1 |
| Build | 0.2 | 0.2 |
| All of `make check` | 11.4 | 21.4 |

The rest of the job is starting the machine, fetching the code, and loading or saving the cache. It takes 6.5 seconds as a median, and between 4 and 15 on warm runs. That is a large part of why runs differ.

- **The tests are the largest part.** Most of them start other programs: `make check` itself, git and Go. That is slow compared with a test that only calls a function.
- **The first step to use Go pays extra.** The rules take about 3 seconds on GitHub and about 0.2 on the session's machine. Before the rules existed, vet came first, and it took 2 to 3 seconds in most warm runs. Now it takes 0.7. Why the first step is slow was not found.
- **Runs of the same commit differ a lot.** The five warm runs of one commit took 14 to 22 seconds. One run says little.

## Cold runs

A cold run happens when the Go version on GitHub's machine changes, when a dependency changes, or when the saved cache is gone. [GitHub removes a cache that nobody has used for 7 days](https://docs.github.com/en/actions/reference/workflows-and-actions/dependency-caching). So the first run after a quiet week is cold.

To make them, a draft pull request ([#35](https://github.com/AdamAkhlaq/factory-of-one/pull/35)) changed a comment in `go.mod` five times. The name of the cache holds a hash of that file, so each change started without a cache. Its description was then edited five times, which ran the last commit again with a warm cache. It was closed without merging.

| Run | Cache | Job | Rules | Vet | Tests | All of `make check` |
| --- | --- | --- | --- | --- | --- | --- |
| [53149693634](https://github.com/AdamAkhlaq/factory-of-one/actions/runs/53149693634) | cold | 34 | 8.9 | 2.8 | 12.5 | 24.7 |
| [53149791524](https://github.com/AdamAkhlaq/factory-of-one/actions/runs/53149791524) | cold | 25 | 7.0 | 2.1 | 8.6 | 18.3 |
| [53149861762](https://github.com/AdamAkhlaq/factory-of-one/actions/runs/53149861762) | cold | 27 | 7.6 | 2.5 | 10.1 | 20.7 |
| [53149939653](https://github.com/AdamAkhlaq/factory-of-one/actions/runs/53149939653) | cold | 31 | 9.3 | 2.9 | 12.9 | 25.6 |
| [53150025512](https://github.com/AdamAkhlaq/factory-of-one/actions/runs/53150025512) | cold | 28 | 7.8 | 2.9 | 10.0 | 21.4 |
| [53150099045](https://github.com/AdamAkhlaq/factory-of-one/actions/runs/53150099045) | warm | 20 | 2.5 | 0.7 | 10.6 | 14.3 |
| [53150152711](https://github.com/AdamAkhlaq/factory-of-one/actions/runs/53150152711) | warm | 22 | 2.9 | 0.8 | 10.6 | 14.9 |
| [53150213370](https://github.com/AdamAkhlaq/factory-of-one/actions/runs/53150213370) | warm | 14 | 0.3 | 0.4 | 8.3 | 9.6 |
| [53150254912](https://github.com/AdamAkhlaq/factory-of-one/actions/runs/53150254912) | warm | 16 | 2.4 | 0.7 | 7.3 | 10.8 |
| [53150298245](https://github.com/AdamAkhlaq/factory-of-one/actions/runs/53150298245) | warm | 16 | 2.4 | 0.6 | 7.3 | 10.9 |

## Is the docs-only fast path worth it?

**No. It saves about 1.2 seconds.** When only docs change, `make check` skips format, vet and build. On warm runs that did all the steps, those three took 1.2 seconds together, and 1.6 at most. The rules and the tests take the time, and they run on every change because both read the docs.

| Warm runs | Runs | Median job time |
| --- | --- | --- |
| Docs only, with the three steps skipped | 23 | 20 |
| Docs only, with every step run: pushes to `main`, and runs just after a merge | 12 | 18.5 |
| Changes that touch code | 13 | 18 |

The docs-only runs were not even faster. The difference is smaller than the normal spread between runs.

The cost is real: a list of changed files that has to be right in three settings (GitHub, a session and a laptop), and the tests that guard it. Review found it unsafe once already, when it skipped the tests as well.

**Recommendation: remove it.** The brief asks for a fast path, so this is the developer's decision. It would be its own high-risk pull request, because it changes `scripts/**`. Cold runs would become up to about 4 seconds slower for docs-only changes.

## Will the budget hold?

For the median, yes, for now. There are about 10 seconds to spare. Two things will use them up.

### The saved cache is frozen

**Fixed since, in issue [#53](https://github.com/AdamAkhlaq/factory-of-one/issues/53).** Every merge to `main` now saves a fresh cache. The rest of this section says how it was when this was measured.

The name of the cache holds the Go version and a hash of `go.mod` and `go.sum`. When a cache with that name exists, GitHub loads it and does not save a new one. The logs of warm runs say so: "Cache hit occurred on the primary key …, not saving cache". `go.mod` has not changed since the first pull request. So every warm run starts from the build output of that day, and compiles everything that was added since, every time.

Review of this page found this, and it was measured again on the session's machine. A cache was filled at the first pull request. Then the Go steps ran on today's code, in seconds, twice each:

| Starting from | Go steps |
| --- | --- |
| The old cache, today's code | 1.4 and 1.5 |
| The old cache, today's code and one new import, `net/http` | 7.8 and 8.0 |
| No cache at all | 8.3 and 8.2 |

**One import from the standard library can cost a warm run almost as much as having no cache.** No dependency is needed for that. On GitHub's machine the difference between warm and cold is about 8 seconds, so the median could move from 19.5 to about 28.

The fix is small: save a new cache for each commit on `main`, and let a pull request load the newest one. That changes `.github/workflows/ci.yml`, so it is its own high-risk pull request.

### The code and the tests grow

The ten runs just before these 53 spent between 3.5 and 6.3 seconds on the tests, with a median of 4.7. Now it is 8.

- **More tests that start programs.** Stage 1 adds real commands. Test them by calling the function, and keep a few tests that run the whole program.
- **The first dependency.** It makes cold runs slower, and they have 2 seconds left.
- **A linter, if one is added.** The brief lists it. It was not measured here.

What to do, in this order:

1. **Done since:** refresh the cache, as described above. Do this one early: it is cheap, and it gets worse with every change.
2. Watch the median. The build metrics will show it for every pull request.
3. When warm runs pass 25 seconds, look at the slowest tests first.
4. Then run the steps side by side. They run one after another today.

The target does not need to change.

## The commands

The first lists the jobs, with their time in the queue and their job time. The second reads each job's log:

```sh
export R=repos/AdamAkhlaq/factory-of-one
gh api --paginate "$R/actions/runs?per_page=100&created=2026-12-31T11:00:00Z..2027-01-01T14:14:59Z" --jq '.workflow_runs[].id' |
  xargs -P 8 -I{} gh api "$R/actions/runs/{}/jobs" --jq '.jobs[]
    | select(.name == "check" and .conclusion == "success")
    | [.run_id, .id, (.started_at | fromdate) - (.created_at | fromdate), (.completed_at | fromdate) - (.started_at | fromdate)] | @tsv' |
  sort -n > jobs.tsv
```

```sh
export R=repos/AdamAkhlaq/factory-of-one
one() {
  log=$(gh api "$R/actions/jobs/$2/logs")
  cache=cold; grep -q 'Cache restored' <<<"$log" && cache=warm
  steps=$(grep -oE ' (rules|format|vet|tests|build|total) +[0-9]+\.[0-9]$' <<<"$log" | awk '{printf "%s=%s ", $1, $2}')
  printf '%s\t%s\t%s\t%s\t%s\n' "$1" "$3" "$4" "$cache" "$steps"
}
export -f one
xargs -P 8 -L 1 bash -c 'one "$@"' _ < jobs.tsv | sort -n > runs.tsv
```

This prints the median, the 95th percentile and the worst job time. Put `$2` in place of `$3` for the time in the queue, and `cold` in place of `warm` for cold runs:

```sh
awk -F'\t' '$4 == "warm" {print $3}' runs.tsv | sort -n |
  awk '{a[NR] = $1} END {m = NR % 2 ? a[(NR+1)/2] : (a[NR/2] + a[NR/2+1]) / 2; print NR, m, a[int(.95*NR + .9999)], a[NR]}'
```

This prints the median of one step. Put another step's name in place of `tests`:

```sh
awk -F'\t' '$4 == "warm"' runs.tsv | grep -o 'tests=[0-9.]*' | cut -d= -f2 | sort -n |
  awk '{a[NR] = $1} END {print NR, NR % 2 ? a[(NR+1)/2] : (a[NR/2] + a[NR/2+1]) / 2}'
```

A run with no `vet=` in it took the fast path. Which of the others changed only docs was read from the files of each pull request or commit.

This measures the frozen cache. Run it in a clone. The first line of the times is today's code, the second has one more import, and the third has no cache:

```sh
export GOTOOLCHAIN=local T=$(mktemp -d)
git worktree add -q --detach $T/old 8603f06
git worktree add -q --detach $T/new ab346e4
steps() { go run ./scripts/repocheck; go vet ./...; go test -count=1 -run XXX ./...; go build ./...; }
(cd $T/old && export GOCACHE=$T/one && go vet ./... && go build ./... && go test -run XXX ./...) > /dev/null
cp -r $T/one $T/two
cd $T/new
export GOCACHE=$T/one; time steps > /dev/null 2>&1
printf 'package cli\n\nimport "net/http"\n\nvar _ = http.DefaultClient\n' > internal/cli/x.go
export GOCACHE=$T/two; time steps > /dev/null 2>&1
rm internal/cli/x.go
export GOCACHE=$T/three; time steps > /dev/null 2>&1
```

GitHub deletes logs after a while, so these are the other 43 runs as they were read. All were warm. Each line has the run's number and its job time in seconds:

```text
52954650172 22
52956338022 16
52957908138 21
52960406787 17
52960578161 18
52960822839 18
52960939914 21
52961326730 18
52961685458 23
52962559026 16
52962641883 18
52962715677 20
52963081926 21
52966746707 20
52966804413 16
52966938705 18
52966967146 18
52966970842 19
52967154220 22
52968596539 17
52974845587 21
52975011597 20
52975139411 15
52975146049 16
52975246430 13
52975286125 20
52975832605 17
52975918642 29
52984959217 22
52984964980 15
52985121253 22
52985905444 16
52986092551 18
52986558441 26
53147892783 17
53147930241 23
53148114582 21
53148515697 23
53149461654 19
53149467409 21
53149507040 21
53149825367 23
53150196038 24
```

## Not tested

- Another machine size. GitHub sells faster ones.
- Busy hours. All runs were on two days, by one person, so the queue was always short.
- Runs that failed. Only successful runs were counted. One run in this time was cancelled, and it was left out.
- How much the frozen cache costs on GitHub's own machine. The figures above are from another machine.
