// The builder's own tests. They cover what the acceptance tests cannot see
// from the outside. This file is in package main, so it can call the
// program's functions directly.
package main

import (
	"math"
	"strings"
	"testing"
	"time"
)

func TestPercentile(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name   string
		values []float64
		p      float64
		want   float64
	}{
		{"median of an odd number", []float64{9, 1, 5}, 50, 5},
		{"median of an even number", []float64{4, 1, 3, 2}, 50, 2.5},
		{"p95 of a few is the largest", []float64{10, 30, 20}, 95, 30},
		{"p95 of twenty leaves out one", []float64{20, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19}, 95, 19},
	} {
		if got := percentile(tc.values, tc.p); got != tc.want {
			t.Errorf("%s: got %v, want %v", tc.name, got, tc.want)
		}
	}
	if got := percentile(nil, 50); !math.IsNaN(got) {
		t.Errorf("without values: got %v, want NaN", got)
	}
}

// Editing a description after the merge starts CI again on the same commit.
// That run, one of another job and one that has not ended do not count.
func TestLastJobSeconds(t *testing.T) {
	t.Parallel()
	start := time.Date(2026, 12, 31, 10, 0, 0, 0, time.UTC)
	run := func(name string, minute, seconds int) checkRun {
		from := start.Add(time.Duration(minute) * time.Minute)
		to := from.Add(time.Duration(seconds) * time.Second)
		r := checkRun{Name: name, StartedAt: &from, CompletedAt: &to}
		r.App.Slug = "github-actions"
		return r
	}
	running := run("check", 3, 0)
	running.CompletedAt = nil
	runs := []checkRun{run("check", 2, 22), run("check", 0, 18), run("other", 3, 40), running, run("check", 30, 99)}

	got := lastJobSeconds(runs, start.Add(10*time.Minute))
	if got == nil || *got != 22 {
		t.Errorf("got %v, want 22 seconds", got)
	}
	if got := lastJobSeconds(nil, start); got != nil {
		t.Errorf("without runs: got %v, want nil", *got)
	}
}

// Two old pull requests went to the developer with open blockers before the
// label was in use. Only their records say so, under two names.
func TestNeedsHumanFromTheRecord(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name string
		rec  object
		want *bool
	}{
		{"needs_human", object{"review": object{"needs_human": true}}, ptr(true)},
		{"reached_needs_human", object{"review": object{"reached_needs_human": true}}, ptr(true)},
		{"neither", object{"review": object{"rounds": 2.0}}, ptr(false)},
		{"the value is unknown", object{"review": object{"needs_human": "unknown"}}, nil},
		{"the review is unknown", object{"review": "unknown"}, nil},
		{"no record", nil, nil},
	} {
		got := needsHuman(pull{}, group(tc.rec, "review"))
		if (got == nil) != (tc.want == nil) || got != nil && *got != *tc.want {
			t.Errorf("%s: got %v, want %v", tc.name, got, tc.want)
		}
	}
}

// The coordinator's tokens are not known, so there is no total for every
// agent. The subagents have a sum of their own. An agent that is listed only
// to say that it did not run is left out.
func TestTokens(t *testing.T) {
	t.Parallel()
	kinds := object{"input": 1.0, "output": 20.0, "cache_read": 300.0, "cache_write": 4000.0}
	agents := []any{
		object{"role": "coordinator and builder", "tokens": "unknown"},
		object{"role": "test writer", "used": false},
		object{"role": "reviewer A: spec", "tokens": kinds},
		object{"role": "reviewer B: risk", "tokens": 50000.0},
	}
	if got := overAgents(agents, true, tokens); got != nil {
		t.Errorf("every agent: got %v, want nil", *got)
	}
	if got := overAgents(agents, false, tokens); got == nil || *got != 54321 {
		t.Errorf("subagents: got %v, want 54321", got)
	}
	// A list without the coordinator is not every agent.
	if got := overAgents(agents[2:], true, tokens); got != nil {
		t.Errorf("no coordinator: got %v, want nil", *got)
	}
}

func TestStopsAddUpTheWait(t *testing.T) {
	t.Parallel()
	full := object{"asked_at": "2026-12-31T10:00:00Z", "answered_at": "2026-12-31T10:20:30Z"}
	if n, minutes := stops([]any{full, full}); *n != 2 || *minutes != 41 {
		t.Errorf("got %v stops and %v minutes, want 2 and 41", *n, *minutes)
	}
	// A date without a time is not enough to know how long it took.
	if n, minutes := stops([]any{full, object{"answered_at": "2027-01-01"}}); *n != 2 || minutes != nil {
		t.Errorf("got %v stops and %v minutes, want 2 and nil", *n, minutes)
	}
}

func TestIssueGap(t *testing.T) {
	t.Parallel()
	review := func(round object) object { return object{"reviewer_a": object{"round_1": round}} }
	for _, tc := range []struct {
		name string
		in   object
		want *float64
	}{
		{"the record says it", review(object{"blockers": 3.0, "blockers_caused_by_issue_gap": 2.0}), ptr(2.0)},
		{"no blocker at all", review(object{"blockers": 0.0}), ptr(0.0)},
		{"blockers, but no number", review(object{"blockers": 3.0}), nil},
		{"no review", nil, nil},
	} {
		got := issueGap(tc.in)
		if (got == nil) != (tc.want == nil) || got != nil && *got != *tc.want {
			t.Errorf("%s: got %v, want %v", tc.name, got, tc.want)
		}
	}
}

// What the record holds for the questions about cost and yap reaches the page.
func TestPageShowsIssueChangesGapsAndMinutes(t *testing.T) {
	t.Parallel()
	got := page([]line{{PR: 1, StartedFrom: ptr("yap"), IssueChanges: ptr(41.0), IssueGapBlockers: ptr(42.0), SubagentMinutes: ptr(43.5)}})
	for _, want := range []string{"| 41 | 42 |", "| 43.5 minutes |"} {
		if !strings.Contains(got, want) {
			t.Errorf("the page does not hold %q", want)
		}
	}
}

// A title comes from a pull request and the page is public, so a title must
// not be able to add a link or a picture, or to break its table.
func TestEscape(t *testing.T) {
	t.Parallel()
	got := escape("![x](https://example.com) a \\| b <b>\r\n`c`")
	if strings.ContainsAny(got, "[]|\\<`\r\n") {
		t.Errorf("got %q, want no character that Markdown acts on", got)
	}
}
