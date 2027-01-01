// The made-up GitHub that the acceptance tests run on: its pull requests, its
// issues and the run records in the descriptions. The fake `gh` in
// fakegh_test.go serves it.
//
// The facts are chosen so that a mistake shows. For example, the numbers of
// old tokens add up to a figure that appears nowhere else.
package main_test

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// unknown is what a run record says when a value could not be confirmed.
const unknown = "unknown"

// The numbers of the pull requests that the tests name.
const (
	prOld        = 3   // merged before pull request 25, so its token figures are not totals
	prOldTrap    = 12  // as above, and its description also holds another JSON block
	prNoRecord   = 14  // a description without a run record
	prBadJSON    = 16  // a record with a mistake in the JSON
	prNullBody   = 18  // no description at all
	prEmpty      = 22  // the record of the pull request template, {}
	prFull       = 27  // everything is known; the description has Windows line endings
	prUnknown    = 29  // every value is "unknown"
	prTwoRuns    = 31  // the first push failed; it has the needs-human label
	prClosed     = 33  // closed without merging, with a good record
	prStageOne   = 34  // the first pull request of stage 1
	prFirstShape = 40  // the first of the pull requests in shapePulls
	prFiller     = 300 // the first of the fillers
	fillers      = 101 // closed without merging, enough to fill a page of 100
	prLast       = 500 // merged, and on another page than the others
	prOpen       = 501 // still open
)

// wantLine is what the data must say about one pull request. A nil is a null.
type wantLine struct {
	issue, stage, risk, startedFrom any
	buildAttempts, reviewRounds     any
	needsHuman                      bool
	stops                           any // how many
	firstPushPassed                 any
}

// wantLines holds the merged pull requests whose every documented field is
// checked. The ones without a usable record are in TestPullRequestsWithoutARecord.
//
// The numbers are float64 because that is what encoding/json makes of every
// JSON number when it is not told what type to expect.
var wantLines = map[int]wantLine{
	prOld:      {2.0, 0.0, "high", "brief", 1.0, 1.0, false, 1.0, true},
	prOldTrap:  {11.0, 0.0, "high", "yap", 2.0, 2.0, false, 0.0, true},
	prFull:     {26.0, 0.0, "low", "plain request", 1.0, 1.0, false, 0.0, true},
	prTwoRuns:  {30.0, 0.0, "high", "brief", 2.0, 2.0, true, 2.0, false},
	prStageOne: {32.0, 1.0, "low", "yap", 1.0, 1.0, false, 0.0, true},
	prLast:     {499.0, 1.0, "high", "brief", 1.0, 1.0, false, 1.0, true},
}

// record returns a run record with the fields in docs/process.md and the
// names inside each group from the run record diagram in
// docs/architecture.md. Every test record starts from it.
func record(number, issue, stage int, risk, startedFrom string) object {
	return object{
		"record_version":                  1,
		"issue":                           issue,
		"pr":                              number,
		"stage":                           stage,
		"risk":                            object{"level": risk, "rule": "a rule", "gate_1": "approved", "gate_2": "approved"},
		"started_from":                    startedFrom,
		"skills_used":                     []object{},
		"build_attempts":                  1,
		"stops":                           []object{},
		"issue_changes_after_build_began": 0,
		"changed_lines":                   object{"additions": addedLines(number), "deletions": deletedLines(number)},
		"merge":                           object{"merged_at": unknown, "commit": unknown, "by": "the developer"},
		"cost":                            unknown,
	}
}

// agents lists one agent for each token figure.
func agents(tokens ...any) []object {
	roles := []string{"coordinator and builder", "test-writer", "reviewer-a", "reviewer-b"}
	var list []object
	for i, n := range tokens {
		list = append(list, object{
			"role": roles[i], "round": 1, "model_asked": "opus", "model_used": "claude-opus-5-6",
			"effort_asked": "high", "effort_used": unknown, "minutes": 5.5, "tokens": n,
		})
	}
	return list
}

// reviewRound is what one reviewer found in one round.
func reviewRound(reviewer string, round int, blockers any) object {
	o := object{
		"round": round, "blockers": blockers, "blockers_with_proof": blockers,
		"blockers_downgraded": 0, "blockers_caused_by_issue_gap": 0, "minor": 4,
	}
	if reviewer != "" {
		o["reviewer"] = reviewer
	}
	return o
}

// review returns the review group for a and b blockers in round one. With two
// rounds, the second one finds nothing.
func review(rounds int, a, b any) object {
	var list []object
	for n := 1; n <= rounds; n++ {
		if n > 1 {
			a, b = 0, 0
		}
		list = append(list, reviewRound("A", n, a), reviewRound("B", n, b))
	}
	return object{"rounds": rounds, "reviewers": list, "backlog_issue": nil}
}

// ciGroup returns the ci group for the runs of a pull request.
func ciGroup(runs ...ciRun) object {
	var list []object
	for _, r := range runs {
		list = append(list, object{"commit": "abc1234", "job_seconds": r.Seconds, "queue_seconds": queueSeconds})
	}
	return object{"first_push_passed": runs[0].Passed, "runs": list}
}

// stop is one time the coordinator stopped for the developer.
func stop(about string) object {
	return object{"about": about, "why": "high risk", "asked_at": "2026-12-30T10:00:00Z", "answered_at": "2026-12-30T10:20:00Z"}
}

// description puts a record at the end of a description, as the template has it.
func description(issue int, rec any) string {
	// MarshalIndent writes the JSON over several lines, as a person would.
	data, err := json.MarshalIndent(rec, "", "  ")
	if err != nil {
		panic(err)
	}
	return fmt.Sprintf("Closes #%d\n\n## Summary\n\nAn example.\n\n## Run record\n\n```json\n%s\n```\n", issue, data)
}

func addedLines(number int) int   { return 2000 + number }
func deletedLines(number int) int { return 1000 + number }

// openedAt gives every item its own time, in the order of the numbers.
func openedAt(number int) string {
	start := time.Date(2026, 11, 2, 9, 0, 0, 0, time.UTC)
	return start.Add(time.Duration(number) * 3 * time.Hour).Format(time.RFC3339)
}

// merged returns a merged pull request.
func merged(number int, title string, body *string, runs ...ciRun) pull {
	return pull{
		Number: number, Title: title, Body: body, Merged: true,
		OpenedAt:  openedAt(number),
		ClosedAt:  parseTime(openedAt(number)).Add(50 * time.Minute).Format(time.RFC3339),
		Additions: addedLines(number), Deletions: deletedLines(number),
		Runs: runs,
	}
}

// A few names for the CI runs. Every length is used once, so a median can be
// recognised on the page.
func passed(seconds int) ciRun { return ciRun{true, seconds} }
func failed(seconds int) ciRun { return ciRun{false, seconds} }

// text returns a pointer to its argument. Go has no &"some text", and a pull
// request needs a pointer so that it can have no description at all.
func text(s string) *string { return &s }

// The token figures of the two old pull requests, and what nobody may make
// of them: a sum for one pull request, or a sum for both.
var (
	oldTokens    = []any{100003, 200030}
	trapTokens   = []any{400300, 103000}
	forbiddenSum = []int{300033, 503300, 803333}
)

// makeWorld builds the made-up GitHub.
func makeWorld() world {
	var w world
	add := func(p pull) { w.Pulls = append(w.Pulls, p) }

	old := record(prOld, 2, 0, "high", "brief")
	old["agents"], old["review"], old["ci"] = agents(oldTokens...), review(1, 0, 1), ciGroup(passed(18))
	old["stops"] = []object{stop("approve the plan")}
	add(merged(prOld, "feat: add the first thing", text(description(2, old)), passed(18)))

	trap := record(prOldTrap, 11, 0, "high", "yap")
	trap["build_attempts"] = 2
	trap["agents"], trap["review"], trap["ci"] = agents(trapTokens...), review(2, 2, 0), ciGroup(passed(21))
	// The record is the JSON block at the end. This one is only an example.
	example := "An example of a config:\n\n```json\n{\"build_attempts\": 88, \"stage\": 4}\n```\n\n"
	add(merged(prOldTrap, `feat: handle "quotes", <tags> & a | pipe`, text(example+description(11, trap)), passed(21)))

	add(merged(prNoRecord, "docs: say more", text("Closes #13\n\nA short note, and no record.\n")))
	bad := strings.Replace(description(15, record(prBadJSON, 15, 0, "low", "brief")), `"record_version": 1,`, `"record_version": 1,,`, 1)
	add(merged(prBadJSON, "docs: say even more", &bad))
	add(merged(prNullBody, "docs: say nothing", nil))
	add(merged(prEmpty, "docs: keep the template", text(description(21, object{}))))

	full := record(prFull, 26, 0, "low", "plain request")
	full["agents"], full["review"], full["ci"] = agents(1100000, 220000, 33000, 4400), review(1, 1, 0), ciGroup(passed(24))
	// A description edited on the website has Windows line endings.
	add(merged(prFull, "docs: explain the thing", text(strings.ReplaceAll(description(26, full), "\n", "\r\n")), passed(24)))

	nothing := object{"record_version": 1, "issue": 28, "pr": prUnknown}
	for _, name := range []string{
		"stage", "risk", "started_from", "skills_used", "agents", "build_attempts", "review",
		"stops", "issue_changes_after_build_began", "changed_lines", "ci", "cost", "merge",
	} {
		nothing[name] = unknown
	}
	add(merged(prUnknown, "docs: know nothing", text(description(28, nothing))))

	two := record(prTwoRuns, 30, 0, "high", "brief")
	two["build_attempts"] = 2
	two["stops"] = []object{stop("approve the plan"), stop("blockers after round two")}
	// Inside a group that is there, one value is unknown.
	two["agents"], two["review"], two["ci"] = agents(unknown, unknown), review(2, unknown, 0), ciGroup(failed(20), passed(25))
	p := merged(prTwoRuns, "fix: mend the thing", text(description(30, two)), failed(20), passed(25))
	p.Labels = []string{"risk:high", "needs-human"}
	add(p)

	p = merged(prClosed, "feat: never merged", text(description(28, record(prClosed, 28, 0, "low", "brief"))), passed(26))
	p.Merged = false
	add(p)

	one := record(prStageOne, 32, 1, "low", "yap")
	one["agents"], one["review"], one["ci"] = agents(51000, 6100), review(1, 0, 0), ciGroup(passed(27))
	add(merged(prStageOne, "feat: start the next stage", text(description(32, one)), passed(27)))

	for _, p := range shapePulls() {
		add(p)
	}
	for n := prFiller; n < prFiller+fillers; n++ {
		p := merged(n, "chore: an update that was not wanted", text("An update.\n"))
		p.Merged = false
		add(p)
	}

	last := record(prLast, 499, 1, "high", "brief")
	last["agents"], last["review"], last["ci"] = agents(71000, 8100), review(1, 0, 0), ciGroup(passed(28))
	last["stops"] = []object{stop("approve the plan")}
	add(merged(prLast, "feat: add the last thing", text(description(499, last)), passed(28)))

	p = merged(prOpen, "feat: still open", text(description(28, record(prOpen, 28, 1, "low", "brief"))), passed(29))
	p.Merged, p.ClosedAt = false, ""
	add(p)

	// Every number below prLast that is not a pull request is an issue.
	for n := 1; n < prLast; n++ {
		taken := false
		for _, p := range w.Pulls {
			taken = taken || p.Number == n
		}
		if !taken {
			w.Issues = append(w.Issues, issue{Number: n, Title: fmt.Sprintf("Issue %d", n), OpenedAt: openedAt(n)})
		}
	}
	return w
}

// What the record of every pull request in shapePulls says, in its own shape.
const (
	shapeBlockersA = 2
	shapeBlockersB = 1
	shapeTokens    = 760000
	shapeCost      = 12.34
)

// shapePulls returns pull requests whose records all say the same thing in
// different shapes.
//
// docs/architecture.md gives the names inside each group of a run record, but
// says that no file fixes them yet, and it does not say under which name a
// group holds its list. So a test cannot know in which shape the real records
// keep the blockers, the job seconds, the tokens or the cost. It can ask for
// two things: a shape that the program reads is read correctly, and one that
// it does not read gives null, never a wrong number. To add a shape, add it
// to one of the lists below.
func shapePulls() []pull {
	const a, b = "reviewer_a", "reviewer_b"
	// Round two finds nothing, so round one and the total are the same.
	roundsOf := func(blockers int) []object {
		return []object{reviewRound("", 1, blockers), reviewRound("", 2, 0)}
	}
	flat := func(nameA, nameB string) []object {
		return []object{
			reviewRound(nameA, 1, shapeBlockersA), reviewRound(nameB, 1, shapeBlockersB),
			reviewRound(nameA, 2, 0), reviewRound(nameB, 2, 0),
		}
	}
	reviews := []object{
		{"rounds": 2, "reviewers": flat("A", "B")},
		{"rounds": 2, "findings": flat("reviewer-a", "reviewer-b")},
		{"rounds": 2, "results": flat("Reviewer A: spec", "Reviewer B: risk")},
		{"rounds": 2, "reviewer_rounds": flat("Reviewer A", "Reviewer B")},
		{"rounds": 2, "by_reviewer": flat(a, b)},
		{"rounds": 2, a: roundsOf(shapeBlockersA), b: roundsOf(shapeBlockersB)},
		{"rounds": 2, "reviewers": object{a: roundsOf(shapeBlockersA), b: roundsOf(shapeBlockersB)}},
		{"rounds": 2, a: reviewRound("", 1, shapeBlockersA), b: reviewRound("", 1, shapeBlockersB)},
		{"rounds": 2,
			a: object{"round_1": reviewRound("", 1, shapeBlockersA), "round_2": reviewRound("", 2, 0)},
			b: object{"round_1": reviewRound("", 1, shapeBlockersB), "round_2": reviewRound("", 2, 0)}},
	}
	// Each of these adds the job seconds of one run to the ci group.
	jobs := []func(ci object, seconds int){
		func(ci object, s int) { ci["runs"] = []object{{"job_seconds": s, "queue_seconds": queueSeconds}} },
		func(ci object, s int) { ci["job_seconds"] = s },
		func(ci object, s int) { ci["job_seconds"] = []int{s} },
	}
	// Each of these adds the same tokens and the same cost to a record.
	usages := []func(rec object){
		func(rec object) { rec["cost"] = object{"tokens": shapeTokens, "usd": shapeCost} },
		func(rec object) { rec["cost"] = object{"tokens": shapeTokens, "cost_usd": shapeCost} },
		func(rec object) { rec["cost"] = object{"tokens": shapeTokens, "total_usd": shapeCost} },
		func(rec object) { rec["cost"] = object{"total_tokens": shapeTokens, "total_cost_usd": shapeCost} },
		// The name that the real records use.
		func(rec object) { rec["cost"] = object{"pr_usd": shapeCost} },
		func(rec object) { // the cost and the tokens stand with the agent
			rec["agents"].([]object)[0]["cost_usd"] = shapeCost
			rec["cost"] = unknown
		},
	}

	var pulls []pull
	for i, group := range reviews {
		number := prFirstShape + i
		seconds := 30 + i*i // uneven steps, so that the median is not the mean
		rec := record(number, 38, 0, "high", "brief")
		ci := object{"first_push_passed": true}
		jobs[i%len(jobs)](ci, seconds)
		rec["review"], rec["ci"], rec["agents"] = group, ci, agents(shapeTokens)
		usages[i%len(usages)](rec)
		pulls = append(pulls, merged(number, fmt.Sprintf("feat: use shape %d", i+1), text(description(38, rec)), passed(seconds)))
	}
	return pulls
}
