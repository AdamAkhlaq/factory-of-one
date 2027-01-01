package main

import (
	"fmt"
	"maps"
	"math"
	"slices"
	"strconv"
	"strings"
)

// unknown is what the page says for a value that nobody recorded.
const unknown = "unknown"

// The two kinds of number on the page. The page explains them.
const (
	exact     = "Exact"
	estimated = "Estimated"
)

// page builds docs/metrics.md. It uses the lines and nothing else, not even
// the date, so the same data always gives the same page.
func page(lines []line) string {
	// A Builder collects text. Fprintf writes into it, as it would to a file.
	var b strings.Builder
	put := func(format string, args ...any) { fmt.Fprintf(&b, format+"\n", args...) }
	// row writes one number: its name, its value, its kind, and how many of
	// the pull requests it rests on.
	row := func(name, value, kind string, n int) {
		put("| %s | %s | %s | %d of %d |", name, value, kind, n, len(lines))
	}
	table := func(question string) {
		put("\n## %s\n\n| What | Value | Kind | Rests on |\n| --- | --- | --- | --- |", question)
	}
	median := func(name, unit, kind string, get func(line) *float64) {
		values := known(lines, get)
		row(name+", median", show(percentile(values, 50), unit), kind, len(values))
	}
	total := func(name, kind string, get func(line) *float64) {
		values := known(lines, get)
		if len(values) == 0 {
			row(name, unknown, kind, 0)
			return
		}
		row(name, show(sum(values), ""), kind, len(values))
	}
	share := func(name string, get func(line) *bool) {
		values := known(lines, get)
		yes := 0
		for _, v := range values {
			if v {
				yes++
			}
		}
		if len(values) == 0 {
			row(name, unknown, exact, 0)
			return
		}
		row(name, fmt.Sprintf("%d of %d", yes, len(values)), exact, len(values))
	}

	put("# Build metrics\n")
	put("How the build of the factory is going, in numbers. Do not edit this page by hand. `go run ./scripts/build-metrics` builds it from [the data](metrics/data.jsonl), which has one line for each merged pull request.")
	put("\n- **Exact** numbers come from GitHub, or were counted one by one in the run records.\n- **Estimated** numbers were noted by hand, or come from a source that is known to miss something.\n- **\"Rests on\"** says how many of the pull requests the number is known for. An unknown value is never counted as zero.\n- These numbers are for watching and not for hitting. Only the CI time has a target.")
	if len(lines) > 0 {
		last := slices.MaxFunc(lines, func(a, b line) int { return a.MergedAt.Compare(b.MergedAt) })
		put("\nThe newest merge in the data is %s, on %s.", link(last.PR), last.MergedAt.UTC().Format("2 January 2006"))
	}

	table("How fast does work move?")
	row("Pull requests merged", strconv.Itoa(len(lines)), exact, len(lines))
	if week := perWeek(lines); week != "" {
		row("Merged per week", week, exact, len(lines))
	} else {
		row("Merged per week", unknown+" until the data covers a week", exact, 0)
	}
	median("From issue opened to merged", "hours", exact, func(l line) *float64 {
		if l.IssueOpenedAt == nil {
			return nil
		}
		return ptr(l.MergedAt.Sub(*l.IssueOpenedAt).Hours())
	})
	median("From pull request opened to merged", "hours", exact, func(l line) *float64 { return ptr(l.MergedAt.Sub(l.OpenedAt).Hours()) })
	median("Waiting for the developer, in each pull request", "minutes", estimated, func(l line) *float64 { return l.WaitedMinutes })
	median("Changed lines", "", exact, func(l line) *float64 { return ptr(float64(l.Additions + l.Deletions)) })

	table("How often is the first attempt right?")
	share("CI passed on the first push", func(l line) *bool { return l.FirstPushPassed })
	share("Built in one attempt", func(l line) *bool { return isOne(l.BuildAttempts) })
	share("Passed review in one round", func(l line) *bool { return isOne(l.ReviewRounds) })
	median("Build attempts", "", exact, func(l line) *float64 { return l.BuildAttempts })
	median("Review rounds", "", exact, func(l line) *float64 { return l.ReviewRounds })
	share("Blockers were still open after round two", func(l line) *bool { return l.NeedsHuman })

	table("Are the reviewers useful?")
	total("Blockers from Reviewer A, who checks the spec", exact, func(l line) *float64 { return l.ReviewerABlockers })
	total("Blockers from Reviewer B, who checks the risk", exact, func(l line) *float64 { return l.ReviewerBBlockers })
	total("Blockers that only one of the two found", exact, func(l line) *float64 { return l.OneReviewerOnly })
	total("Minor points from Reviewer A", exact, func(l line) *float64 { return l.ReviewerAMinor })
	total("Minor points from Reviewer B", exact, func(l line) *float64 { return l.ReviewerBMinor })
	put("\nA blocker that both reviewers raised counts once for each of them, and one that was raised in both rounds counts twice.")

	table("How much needs the developer?")
	share("High risk, so the plan needs approval", func(l line) *bool {
		if l.Risk == nil {
			return nil
		}
		return ptr(*l.Risk == "high")
	})
	total("Times the work stopped for the developer", exact, func(l line) *float64 { return l.Stops })
	median("Stops in each pull request", "", exact, func(l line) *float64 { return l.Stops })

	table("What does it cost?")
	median("Cost of each pull request", "US dollars", estimated, func(l line) *float64 { return l.CostUSD })
	median("Tokens of each pull request, all agents", "", estimated, func(l line) *float64 { return l.Tokens })
	median("Tokens of each pull request, subagents only", "", estimated, func(l line) *float64 { return l.SubagentTokens })
	median("Agent time of each pull request, subagents only", "minutes", estimated, func(l line) *float64 { return l.SubagentMinutes })
	put("\n- Token figures from before pull request %d are not totals, so they are not in the data and are never added up.\n- A session does not report the coordinator's own use for each pull request. Most tokens are text that is read again from a cache, which is cheap.\n- [Spike 3](spikes/03-usage-data.md) explains where better figures can come from.", firstTotal)

	table("Is CI fast?")
	seconds := known(lines, func(l line) *float64 { return l.JobSeconds })
	row("Job time, p50 (the median)", show(percentile(seconds, 50), "seconds"), exact, len(seconds))
	row("Job time, p95", show(percentile(seconds, 95), "seconds"), exact, len(seconds))
	put("\nThe target is a median of 30 seconds or less. This counts the last run before each merge.")

	put("\n## Does `yap` help at the intent stage?\n")
	put("Split by how the issue started. These are counts of a handful of issues, so they prove nothing yet. Every number is exact.\n")
	put("| Started from | Pull requests | Build attempts, median | Review rounds, median | Stops, median | Issue changes after the build began, median | Blockers caused by a gap in the issue, median |\n| --- | --- | --- | --- | --- | --- | --- |")
	groups := map[string][]line{"yap": nil} // listed even when nobody used it
	for _, l := range lines {
		name := unknown
		if l.StartedFrom != nil {
			name = *l.StartedFrom
		}
		groups[name] = append(groups[name], l)
	}
	// A map gives its keys in any order, so sort them.
	for _, name := range slices.Sorted(maps.Keys(groups)) {
		in := groups[name]
		changes := percentile(known(in, func(l line) *float64 { return l.IssueChanges }), 50)
		gaps := percentile(known(in, func(l line) *float64 { return l.IssueGapBlockers }), 50)
		put("| %s | %d | %s | %s | %s |", escape(name), len(in), medians(in), show(changes, ""), show(gaps, ""))
	}

	put("\n## The trend by stage\n")
	put("Every number is exact.\n")
	put("| Stage | Pull requests | Build attempts, median | Review rounds, median | Stops, median | CI job time, median |\n| --- | --- | --- | --- | --- | --- |")
	stages := map[string][]line{}
	for _, l := range lines {
		name := show(math.NaN(), "")
		if l.Stage != nil {
			name = show(*l.Stage, "")
		}
		stages[name] = append(stages[name], l)
	}
	for _, name := range slices.Sorted(maps.Keys(stages)) {
		in := stages[name]
		job := percentile(known(in, func(l line) *float64 { return l.JobSeconds }), 50)
		put("| %s | %d | %s | %s |", name, len(in), medians(in), show(job, "seconds"))
	}

	put("\n## Every pull request\n")
	put("Every number is exact.\n")
	put("| Pull request | Title | Risk | Build attempts | Review rounds | Blockers, A and B | Stops | CI seconds |\n| --- | --- | --- | --- | --- | --- | --- | --- |")
	for _, l := range lines {
		risk := unknown
		if l.Risk != nil {
			risk = *l.Risk
		}
		put("| %s | %s | %s | %s | %s | %s and %s | %s | %s |", link(l.PR), escape(l.Title), escape(risk), cell(l.BuildAttempts),
			cell(l.ReviewRounds), cell(l.ReviewerABlockers), cell(l.ReviewerBBlockers), cell(l.Stops), cell(l.JobSeconds))
	}

	put("\n## What is not here yet\n")
	put("- **Reverts, and fixes within 7 days of a merge.** No record names them yet.\n- **Cost and time for each role.** They come with `facto log`, planned for stage 1.\n- **Blockers downgraded for lack of proof.** The older records name them only sometimes.\n- **Queue time in CI.** Only the oldest records hold it.\n- **The share merged without the developer.** That automation is not built, and no record says it in a fixed form.\n- **Questions asked before an issue was approved, and plans changed at gate 1.** No record holds them. They belong to the question about `yap`.")
	return b.String()
}

// ptr returns a pointer to a value. Go has no &(a + b).
func ptr[T any](v T) *T { return &v }

// known returns the values that are not nil.
func known[T any](lines []line, get func(line) *T) []T {
	var values []T
	for _, l := range lines {
		if v := get(l); v != nil {
			values = append(values, *v)
		}
	}
	return values
}

func isOne(n *float64) *bool {
	if n == nil {
		return nil
	}
	return ptr(*n == 1)
}

func sum(values []float64) float64 {
	total := 0.0
	for _, v := range values {
		total += v
	}
	return total
}

// percentile returns the value that p percent of the values do not go above.
// For the median of an even number of values, it returns the mean of the two
// in the middle. Without values it returns NaN, "not a number".
func percentile(values []float64, p float64) float64 {
	if len(values) == 0 {
		return math.NaN()
	}
	sorted := slices.Sorted(slices.Values(values))
	n := len(sorted)
	if p == 50 && n%2 == 0 {
		return (sorted[n/2-1] + sorted[n/2]) / 2
	}
	return sorted[int(math.Ceil(p/100*float64(n)))-1]
}

// medians returns the three middle columns that two of the tables share.
func medians(lines []line) string {
	var cells []string
	for _, get := range []func(line) *float64{
		func(l line) *float64 { return l.BuildAttempts },
		func(l line) *float64 { return l.ReviewRounds },
		func(l line) *float64 { return l.Stops },
	} {
		cells = append(cells, show(percentile(known(lines, get), 50), ""))
	}
	return strings.Join(cells, " | ")
}

// perWeek returns how many pull requests were merged in a week, on average.
// From less than a week of work it would be a guess, so it returns nothing.
func perWeek(lines []line) string {
	if len(lines) == 0 {
		return ""
	}
	byMerge := func(a, b line) int { return a.MergedAt.Compare(b.MergedAt) }
	days := slices.MaxFunc(lines, byMerge).MergedAt.Sub(slices.MinFunc(lines, byMerge).MergedAt).Hours() / 24
	if days < 7 {
		return ""
	}
	return show(float64(len(lines))/days*7, "")
}

// show writes a number with at most one decimal, commas and a unit.
func show(n float64, unit string) string {
	if math.IsNaN(n) {
		return unknown
	}
	s := strconv.FormatFloat(math.Round(n*10)/10, 'f', -1, 64)
	whole, fraction, hasFraction := strings.Cut(s, ".")
	for i := len(whole) - 3; i > 0; i -= 3 {
		whole = whole[:i] + "," + whole[i:]
	}
	if hasFraction {
		whole += "." + fraction
	}
	return strings.TrimSpace(whole + " " + unit)
}

func cell(n *float64) string {
	if n == nil {
		return unknown
	}
	return show(*n, "")
}

func link(pr int) string {
	return fmt.Sprintf("[#%d](https://github.com/AdamAkhlaq/factory-of-one/pull/%d)", pr, pr)
}

// escape keeps a text from acting as Markdown or HTML, or from breaking the
// table it stands in. Titles and records come from pull requests, and the page
// is public. Each character that could do something becomes a code that the
// browser shows as that character.
func escape(s string) string {
	return strings.NewReplacer("&", "&amp;", "<", "&lt;", "|", "&#124;", `\`, "&#92;", "[", "&#91;", "]", "&#93;",
		"`", "&#96;", "*", "&#42;", "_", "&#95;", "\n", " ", "\r", " ").Replace(s)
}
