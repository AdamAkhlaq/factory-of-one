package main

import (
	"bytes"
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"slices"
	"strings"
	"time"
)

// repo is the start of every request.
const repo = "repos/AdamAkhlaq/factory-of-one"

// pull is what this program needs to know about a pull request. The text
// after each field is a tag: it names the field in GitHub's JSON.
type pull struct {
	Number    int        `json:"number"`
	Title     string     `json:"title"`
	Body      string     `json:"body"` // GitHub's null becomes ""
	CreatedAt time.Time  `json:"created_at"`
	MergedAt  *time.Time `json:"merged_at"` // nil when it was not merged
	Additions int        `json:"additions"`
	Deletions int        `json:"deletions"`
	Labels    []struct {
		Name string `json:"name"`
	} `json:"labels"`
	Head struct {
		SHA string `json:"sha"`
	} `json:"head"`
}

func (p pull) hasLabel(name string) bool {
	for _, l := range p.Labels {
		if l.Name == name {
			return true
		}
	}
	return false
}

// checkRun is one run of a CI job.
type checkRun struct {
	Name        string     `json:"name"`
	StartedAt   *time.Time `json:"started_at"`
	CompletedAt *time.Time `json:"completed_at"` // nil while it runs
	App         struct {
		Slug string `json:"slug"`
	} `json:"app"`
}

// gh asks GitHub for one path with `gh api`, which has the login already. So
// this program never sees a token. With --paginate, gh fetches every page,
// and depending on its version it prints one JSON list or several in a row.
// So gh calls each once for every JSON value that it finds.
func gh(path string, each func(*json.Decoder) error) error {
	cmd := exec.Command("gh", "api", "--method", "GET", "--paginate", path)
	out, err := cmd.Output()
	if err != nil {
		// On a non-zero exit, Output keeps what the command wrote to stderr.
		var exit *exec.ExitError
		if errors.As(err, &exit) {
			return fmt.Errorf("gh api %s: %s", path, strings.TrimSpace(string(exit.Stderr)))
		}
		return fmt.Errorf("gh api %s: %w", path, err)
	}
	// An empty answer is not an empty list. Without this check it would look
	// like a repo without pull requests, and the old data would be lost.
	if len(bytes.TrimSpace(out)) == 0 {
		return fmt.Errorf("gh api %s: the answer is empty", path)
	}
	dec := json.NewDecoder(bytes.NewReader(out))
	for {
		err := each(dec)
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("gh api %s: cannot read the answer: %w", path, err)
		}
	}
}

// ghList asks for a list and returns every item on every page. T stands for
// the type of an item, and the caller chooses it: ghList[pull] gives pulls.
func ghList[T any](path string) ([]T, error) {
	var all []T
	err := gh(path, func(dec *json.Decoder) error {
		var some []T
		if err := dec.Decode(&some); err != nil {
			return err
		}
		all = append(all, some...)
		return nil
	})
	return all, err
}

// collect reads everything from GitHub and returns one line for each merged
// pull request, in order of its number. It writes a warning for each pull
// request whose run record cannot be used.
func collect(warnings io.Writer) ([]line, error) {
	pulls, err := ghList[pull](repo + "/pulls?state=closed&per_page=100")
	if err != nil {
		return nil, err
	}
	// GitHub lists pull requests here too. They do no harm: every number is
	// used once.
	type issue struct {
		Number    int       `json:"number"`
		CreatedAt time.Time `json:"created_at"`
	}
	issues, err := ghList[issue](repo + "/issues?state=all&per_page=100")
	if err != nil {
		return nil, err
	}
	opened := map[int]time.Time{}
	for _, i := range issues {
		opened[i.Number] = i.CreatedAt
	}

	slices.SortFunc(pulls, func(a, b pull) int { return cmp.Compare(a.Number, b.Number) })
	var lines []line
	for _, p := range pulls {
		if p.MergedAt == nil {
			continue // closed without merging
		}
		// The list leaves out the changed lines, so ask for each one by itself.
		err := gh(fmt.Sprintf("%s/pulls/%d", repo, p.Number), func(dec *json.Decoder) error { return dec.Decode(&p) })
		if err != nil {
			return nil, err
		}
		seconds, err := jobSeconds(p)
		if err != nil {
			return nil, err
		}
		rec, err := findRecord(p.Body)
		if err != nil {
			fmt.Fprintf(warnings, "warning: pull request %d: %v\n", p.Number, err)
		}
		lines = append(lines, newLine(p, rec, opened, seconds))
	}
	return lines, nil
}

// jobSeconds returns how long the job `check` took the last time it ran on
// the pull request before the merge. It returns nil if there was no such run.
func jobSeconds(p pull) (*float64, error) {
	var runs []checkRun
	err := gh(repo+"/commits/"+p.Head.SHA+"/check-runs?per_page=100", func(dec *json.Decoder) error {
		var answer struct {
			CheckRuns []checkRun `json:"check_runs"`
		}
		if err := dec.Decode(&answer); err != nil {
			return err
		}
		runs = append(runs, answer.CheckRuns...)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return lastJobSeconds(runs, *p.MergedAt), nil
}

// lastJobSeconds picks the run. Editing a description after the merge starts
// CI again on the same commit, so runs that ended after the merge do not count.
func lastJobSeconds(runs []checkRun, mergedAt time.Time) *float64 {
	var last *checkRun
	for i, r := range runs {
		if r.Name != "check" || r.App.Slug != "github-actions" || r.StartedAt == nil || r.CompletedAt == nil || r.CompletedAt.After(mergedAt) {
			continue
		}
		if last == nil || r.CompletedAt.After(*last.CompletedAt) {
			last = &runs[i]
		}
	}
	if last == nil {
		return nil
	}
	seconds := last.CompletedAt.Sub(*last.StartedAt).Seconds()
	return &seconds
}
