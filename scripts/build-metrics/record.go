package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// firstTotal is the first pull request whose token figures are totals. The
// figures in older run records count only part of what an agent used.
const firstTotal = 25

// line is one line of the data. Most fields are pointers, because a pointer
// can be nil, and nil becomes null in the JSON. That keeps "unknown" apart
// from zero.
type line struct {
	PR            int        `json:"pr"`
	Issue         *float64   `json:"issue"`
	Title         string     `json:"title"`
	Stage         *float64   `json:"stage"`
	Risk          *string    `json:"risk"`
	StartedFrom   *string    `json:"started_from"`
	IssueOpenedAt *time.Time `json:"issue_opened_at"`
	OpenedAt      time.Time  `json:"opened_at"`
	MergedAt      time.Time  `json:"merged_at"`
	Additions     int        `json:"additions"`
	Deletions     int        `json:"deletions"`

	BuildAttempts *float64 `json:"build_attempts"`
	ReviewRounds  *float64 `json:"review_rounds"`
	NeedsHuman    *bool    `json:"needs_human"`

	// Each of these adds up every review round.
	ReviewerABlockers *float64 `json:"reviewer_a_blockers"`
	ReviewerBBlockers *float64 `json:"reviewer_b_blockers"`
	ReviewerAMinor    *float64 `json:"reviewer_a_minor"`
	ReviewerBMinor    *float64 `json:"reviewer_b_minor"`
	OneReviewerOnly   *float64 `json:"blockers_one_reviewer_only"`

	Stops         *float64 `json:"stops"`
	WaitedMinutes *float64 `json:"waited_minutes"` // for the developer, over all stops

	FirstPushPassed *bool    `json:"ci_first_push_passed"`
	JobSeconds      *float64 `json:"ci_job_seconds"`

	Tokens         *float64 `json:"tokens"`          // every agent
	SubagentTokens *float64 `json:"subagent_tokens"` // every agent but the coordinator
	CostUSD        *float64 `json:"cost_usd"`
}

// object is a JSON object whose names are not known beforehand. The run
// records were written by agents and changed shape over time, so this program
// looks values up by name and does not expect any of them to be there.
type object = map[string]any

var (
	// (?s) lets a dot match a line break, and .*? takes as little as it can.
	jsonBlock = regexp.MustCompile("(?s)```json\n(.*?)```")
	closes    = regexp.MustCompile(`(?i)\b(?:close[sd]?|fix(?:e[sd])?|resolve[sd]?) #(\d+)`)
)

// findRecord returns the run record in a description: the JSON block below
// the last heading "Run record".
func findRecord(body string) (object, error) {
	// A description edited on the website has Windows line endings.
	body = strings.ReplaceAll(body, "\r\n", "\n")
	start := strings.LastIndex(body, "## Run record")
	if start < 0 {
		return nil, errors.New("the description has no run record")
	}
	match := jsonBlock.FindStringSubmatch(body[start:])
	if match == nil {
		return nil, errors.New("the run record has no JSON")
	}
	var rec object
	if err := json.Unmarshal([]byte(match[1]), &rec); err != nil {
		return nil, fmt.Errorf("the run record is not valid JSON: %w", err)
	}
	if len(rec) == 0 {
		return nil, errors.New("the run record is empty")
	}
	return rec, nil
}

// newLine puts together what GitHub knows and what the run record says. The
// record may be nil. Reading a name from a nil map is allowed in Go and gives
// nothing, so every value from it is then unknown.
func newLine(p pull, rec object, issueOpened map[int]time.Time, jobSeconds *float64) line {
	review, ci := group(rec, "review"), group(rec, "ci")
	l := line{
		PR: p.Number, Title: p.Title, OpenedAt: p.CreatedAt, MergedAt: *p.MergedAt,
		Additions: p.Additions, Deletions: p.Deletions, JobSeconds: jobSeconds,

		Issue:       number(rec["issue"]),
		Stage:       number(rec["stage"]),
		Risk:        text(group(rec, "risk")["level"]),
		StartedFrom: text(rec["started_from"]),

		BuildAttempts:     number(rec["build_attempts"]),
		ReviewRounds:      number(review["rounds"]),
		ReviewerABlockers: overRounds(review, "reviewer_a", "blockers"),
		ReviewerBBlockers: overRounds(review, "reviewer_b", "blockers"),
		ReviewerAMinor:    overRounds(review, "reviewer_a", "minor"),
		ReviewerBMinor:    overRounds(review, "reviewer_b", "minor"),
		OneReviewerOnly:   number(review["blockers_found_by_one_reviewer_only"]),
		FirstPushPassed:   boolean(ci["first_push_passed"]),
		CostUSD:           number(group(rec, "cost")["pr_usd"]),
	}
	if match := closes.FindStringSubmatch(p.Body); l.Issue == nil && match != nil {
		if n, err := strconv.ParseFloat(match[1], 64); err == nil {
			l.Issue = &n
		}
	}
	if l.Issue != nil {
		if at, ok := issueOpened[int(*l.Issue)]; ok {
			l.IssueOpenedAt = &at
		}
	}
	l.NeedsHuman = needsHuman(p, rec, review)
	l.Stops, l.WaitedMinutes = stops(rec["stops"])
	if p.Number >= firstTotal {
		l.Tokens = tokens(rec["agents"], true)
		l.SubagentTokens = tokens(rec["agents"], false)
	}
	return l
}

// needsHuman says whether review ended with open blockers. The label says so,
// but the two oldest cases are only in the record, under two names. Without a
// label and without a record, nobody knows.
func needsHuman(p pull, rec, review object) *bool {
	yes, no := true, false
	for _, name := range []string{"needs_human", "reached_needs_human"} {
		if b := boolean(review[name]); b != nil && *b {
			return &yes
		}
	}
	switch {
	case p.hasLabel("needs-human"):
		return &yes
	case rec == nil:
		return nil
	}
	return &no
}

// overRounds adds up one number of one reviewer over every review round. The
// record keeps it as review.reviewer_a.round_1.blockers. If a round that took
// place does not give the number, the sum is unknown.
func overRounds(review object, reviewer, name string) *float64 {
	rounds := number(review["rounds"])
	if rounds == nil || *rounds < 1 {
		return nil
	}
	sum := 0.0
	for n := 1; n <= int(*rounds); n++ {
		found := number(group(group(review, reviewer), fmt.Sprintf("round_%d", n))[name])
		if found == nil {
			return nil
		}
		sum += *found
	}
	return &sum
}

// stops returns how often the coordinator stopped for the developer, and how
// many minutes the developer took over all of them. One stop without both
// times makes the minutes unknown.
func stops(value any) (count, minutes *float64) {
	// A type assertion with two results: ok is false when value is no list.
	list, ok := value.([]any)
	if !ok {
		return nil, nil
	}
	n, sum := float64(len(list)), 0.0
	for _, item := range list {
		stop, _ := item.(object)
		asked, err1 := time.Parse(time.RFC3339, fmt.Sprint(stop["asked_at"]))
		answered, err2 := time.Parse(time.RFC3339, fmt.Sprint(stop["answered_at"]))
		if err1 != nil || err2 != nil {
			return &n, nil
		}
		sum += answered.Sub(asked).Minutes()
	}
	sum = math.Round(sum*10) / 10
	return &n, &sum
}

// tokens adds up what the agents used. One unknown figure makes the sum
// unknown, because a part is not a total.
func tokens(value any, withCoordinator bool) *float64 {
	list, _ := value.([]any)
	sum, counted := 0.0, false
	for _, item := range list {
		agent, _ := item.(object)
		role, _ := agent["role"].(string)
		if used := boolean(agent["used"]); used != nil && !*used {
			continue // listed only to say that it did not run
		}
		if !withCoordinator && strings.HasPrefix(role, "coordinator") {
			continue
		}
		n := number(agent["tokens"])
		if kinds, ok := agent["tokens"].(object); ok {
			n = sumOf(kinds, "input", "output", "cache_read", "cache_write")
		}
		if n == nil {
			return nil
		}
		sum, counted = sum+*n, true
	}
	if !counted {
		return nil
	}
	return &sum
}

// sumOf adds up the named numbers of an object, or returns nil if one is not there.
func sumOf(o object, names ...string) *float64 {
	sum := 0.0
	for _, name := range names {
		n := number(o[name])
		if n == nil {
			return nil
		}
		sum += *n
	}
	return &sum
}

// The functions below read one value of a record. Each returns nothing when
// the value is missing or has another type, such as the text "unknown".

func group(o object, name string) object {
	g, _ := o[name].(object)
	return g
}

func number(value any) *float64 {
	if n, ok := value.(float64); ok { // every JSON number becomes a float64
		return &n
	}
	return nil
}

func boolean(value any) *bool {
	if b, ok := value.(bool); ok {
		return &b
	}
	return nil
}

func text(value any) *string {
	if s, ok := value.(string); ok && s != "" && s != "unknown" {
		return &s
	}
	return nil
}
