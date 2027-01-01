// A fake `gh` for the acceptance tests in acceptance_test.go. It answers
// `gh api` read requests from a small made-up GitHub, and never touches the
// network.
//
// The issue leaves open which requests the program makes. So the fake answers
// the usual ways to read pull requests, issues, commits, check runs and
// Actions runs, one page or all pages at a time, with or without --jq. It
// copies what GitHub really does where that matters: a list shows open items
// unless it is asked for others, a page holds 30 items unless it is asked for
// more and never more than 100, and a list of pull requests has no additions
// or deletions.
//
// It refuses everything else: a command other than `gh api`, a request that
// is not a GET, and a request it does not know. Each refusal is written down,
// and a test fails if it finds one. If a reasonable read request is refused,
// the fake is what is wrong, and it should learn the request.
package main_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"
)

// The repository that the fake knows.
const (
	repoOwner = "AdamAkhlaq"
	repoName  = "factory-of-one"
)

// The files in the fake's directory.
const (
	worldFile   = "world.json"  // what the made-up GitHub holds
	callsFile   = "calls.log"   // one line for every call
	refusedFile = "refused.log" // one line for every call that was refused
	failFile    = "fail-from"   // a number: this call and later ones fail
	fakeFailure = "HTTP 502: the made-up GitHub is down"
)

// world is what the made-up GitHub holds.
type world struct {
	Pulls  []pull
	Issues []issue
}

// pull is one pull request.
type pull struct {
	Number    int
	Title     string
	Body      *string // nil when there is no description, which GitHub sends as null
	OpenedAt  string
	ClosedAt  string // "" while it is open
	Merged    bool
	Additions int
	Deletions int
	Labels    []string
	Runs      []ciRun // one for each push that CI checked, oldest first
}

// issue is one issue.
type issue struct {
	Number   int
	Title    string
	OpenedAt string
}

// ciRun is one run of CI on a pull request.
type ciRun struct {
	Passed  bool
	Seconds int // how long the job took
}

// queueSeconds is how long every job waited before it started.
const queueSeconds = 3

// object is one JSON object. The = makes it another name for the same type.
type object = map[string]any

// fakeGH is the whole fake. It gets the arguments after `gh` and returns the
// exit code. TestMain calls it when the test program is started as `gh`.
func fakeGH(dir string, args []string) int {
	call := strings.Join(args, " ")
	count, err := appendLine(filepath.Join(dir, callsFile), call)
	if err != nil {
		fmt.Fprintln(os.Stderr, "fake gh:", err)
		return 1
	}
	if text, err := os.ReadFile(filepath.Join(dir, failFile)); err == nil {
		if from, _ := strconv.Atoi(string(text)); count >= from {
			fmt.Fprintln(os.Stderr, "gh:", fakeFailure)
			return 1
		}
	}
	out, err := answer(dir, args)
	if err != nil {
		fmt.Fprintf(os.Stderr, "fake gh: refused `gh %s`: %v\n", call, err)
		appendLine(filepath.Join(dir, refusedFile), fmt.Sprintf("gh %s: %v", call, err))
		return 1
	}
	os.Stdout.Write(out)
	return 0
}

// appendLine adds one line to a file and returns how many lines it then has.
// O_APPEND keeps lines whole when several processes write at once.
func appendLine(path, line string) (int, error) {
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return 0, err
	}
	// A call may hold a line break, for example inside a --jq filter.
	_, err = f.WriteString(strings.ReplaceAll(line, "\n", " ") + "\n")
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return 0, err
	}
	data, err := os.ReadFile(path)
	return bytes.Count(data, []byte("\n")), err
}

// request is one `gh api` call, taken apart.
type request struct {
	path     string
	query    url.Values
	paginate bool
	slurp    bool
	silent   bool
	jq       string
}

// parseCall reads the arguments of a `gh api` call. Like the real one, it
// sends a POST when fields are given and no method is.
func parseCall(args []string) (request, error) {
	var req request
	if len(args) == 0 || args[0] != "api" {
		return req, fmt.Errorf("only `gh api` is allowed")
	}
	// The flags that take a value, each with its long name.
	long := map[string]string{
		"-X": "--method", "-q": "--jq", "-H": "--header", "-f": "--raw-field",
		"-F": "--field", "-p": "--preview", "--hostname": "--hostname", "--cache": "--cache",
		"--method": "--method", "--jq": "--jq", "--header": "--header",
		"--raw-field": "--raw-field", "--field": "--field", "--preview": "--preview",
	}
	method, endpoint := "", ""
	fields := url.Values{}
	for i := 1; i < len(args); i++ {
		arg := args[i]
		switch arg {
		case "--paginate":
			req.paginate = true
			continue
		case "--slurp":
			req.slurp = true
			continue
		case "--silent":
			req.silent = true
			continue
		}
		if !strings.HasPrefix(arg, "-") {
			if endpoint != "" {
				return req, fmt.Errorf("two endpoints: %q and %q", endpoint, arg)
			}
			endpoint = arg
			continue
		}
		// A value follows its flag as the next argument, after "=", or, for a
		// short flag, straight away, as in -XGET.
		flag, value, joined := strings.Cut(arg, "=")
		if !strings.HasPrefix(arg, "--") && len(arg) > 2 {
			flag, value, joined = arg[:2], strings.TrimPrefix(arg[2:], "="), true
		}
		name, ok := long[flag]
		if !ok {
			return req, fmt.Errorf("the fake does not know the flag %s", flag)
		}
		if !joined {
			if i++; i >= len(args) {
				return req, fmt.Errorf("%s has no value", flag)
			}
			value = args[i]
		}
		switch name {
		case "--method":
			method = strings.ToUpper(value)
		case "--jq":
			req.jq = value
		case "--field", "--raw-field":
			key, text, _ := strings.Cut(value, "=")
			fields.Add(key, text)
		}
	}
	if method == "" && len(fields) > 0 {
		return req, fmt.Errorf("fields without a method make it a POST, which is not a read request")
	}
	if method != "" && method != "GET" {
		return req, fmt.Errorf("%s is not a read request", method)
	}
	if req.slurp && (!req.paginate || req.jq != "") {
		return req, fmt.Errorf("--slurp needs --paginate and does not go with --jq")
	}

	endpoint = strings.TrimPrefix(endpoint, "https://api.github.com")
	endpoint = strings.NewReplacer("{owner}", repoOwner, "{repo}", repoName).Replace(endpoint)
	path, rawQuery, _ := strings.Cut(strings.Trim(endpoint, "/"), "?")
	query, err := url.ParseQuery(rawQuery)
	if err != nil {
		return req, err
	}
	for key, values := range fields {
		query[key] = append(query[key], values...)
	}
	req.path, req.query = path, query
	return req, nil
}

// answer returns what `gh api` would print.
func answer(dir string, args []string) ([]byte, error) {
	req, err := parseCall(args)
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(filepath.Join(dir, worldFile))
	if err != nil {
		return nil, err
	}
	var w world
	if err := json.Unmarshal(data, &w); err != nil {
		return nil, err
	}
	res, err := w.get(req)
	if err != nil {
		return nil, err
	}
	pages, err := res.pages(req)
	if err != nil || req.silent {
		return nil, err
	}

	var out bytes.Buffer
	switch {
	case req.jq != "":
		// The real gh has its own jq inside and runs the filter on one page
		// at a time. It prints null as an empty line.
		for _, page := range pages {
			cmd := exec.Command("jq", "-r", "-c", "("+req.jq+"\n) | if . == null then \"\" else . end")
			cmd.Stdin = bytes.NewReader(toJSON(page))
			cmd.Stdout, cmd.Stderr = &out, os.Stderr
			if err := cmd.Run(); err != nil {
				return nil, fmt.Errorf("could not run jq, which the fake needs for --jq: %v", err)
			}
		}
	case req.slurp:
		out.Write(toJSON(pages))
	case res.list && res.wrap == "":
		// Pages that are arrays come out as one array.
		all := []any{}
		for _, page := range pages {
			all = append(all, page.([]any)...)
		}
		out.Write(toJSON(all))
	default:
		// Pages that are objects come out one after the other.
		for _, page := range pages {
			out.Write(toJSON(page))
		}
	}
	return out.Bytes(), nil
}

// toJSON cannot fail here: everything it gets is a map, a slice, text, a
// number or a bool.
func toJSON(v any) []byte {
	data, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	return data
}

// result is what one endpoint returns: a single object, or a list. Some
// endpoints wrap their list in an object, under the name in wrap.
type result struct {
	one   object
	list  bool
	items []object
	wrap  string
}

func one(o object) result                        { return result{one: o} }
func list(items ...object) result                { return result{list: true, items: items} }
func wrapped(name string, items []object) result { return result{list: true, items: items, wrap: name} }

// pages cuts a result into pages: the one that was asked for, or all of them.
func (res result) pages(req request) ([]any, error) {
	if !res.list {
		return []any{res.one}, nil
	}
	size, number := 30, 1
	for key, target := range map[string]*int{"per_page": &size, "page": &number} {
		if text := req.query.Get(key); text != "" {
			n, err := strconv.Atoi(text)
			if err != nil || n < 1 {
				return nil, fmt.Errorf("%s=%q is not a number from 1", key, text)
			}
			*target = n
		}
	}
	size = min(size, 100)

	var pages []any
	for {
		from := min((number-1)*size, len(res.items))
		to := min(from+size, len(res.items))
		page := []any{}
		for _, item := range res.items[from:to] {
			page = append(page, item)
		}
		if res.wrap == "" {
			pages = append(pages, page)
		} else {
			pages = append(pages, object{"total_count": len(res.items), res.wrap: page})
		}
		number++
		if !req.paginate || to == len(res.items) {
			return pages, nil
		}
	}
}

// get finds the answer to a request.
func (w world) get(req request) (result, error) {
	unknown := fmt.Errorf("the fake does not know this request")
	parts := strings.Split(req.path, "/")
	if req.path == "search/issues" {
		if err := knownQuery(req.query, "q", "sort", "order"); err != nil {
			return result{}, err
		}
		return w.search(req.query.Get("q"))
	}
	if len(parts) < 3 || parts[0] != "repos" || parts[1] != repoOwner || parts[2] != repoName {
		return result{}, unknown
	}
	parts = parts[3:]
	if len(parts) == 0 {
		return one(object{"name": repoName, "full_name": repoOwner + "/" + repoName, "default_branch": "main"}), nil
	}

	// A path such as pulls/12/commits has a kind, a number and a rest.
	kind, id, rest := parts[0], "", ""
	if len(parts) > 1 {
		id, rest = parts[1], strings.Join(parts[2:], "/")
	}
	if id == "" {
		switch kind {
		case "pulls":
			return w.listPulls(req.query)
		case "issues":
			return w.listIssues(req.query)
		case "commits":
			return w.listCommits(req.query)
		}
		return result{}, unknown
	}
	if kind == "actions" {
		return w.actions(parts[1:], req.query)
	}
	if kind == "commits" {
		return w.commit(id, rest, req.query)
	}
	if err := knownQuery(req.query); err != nil {
		return result{}, err
	}
	number, err := strconv.Atoi(id)
	if err != nil {
		return result{}, unknown
	}
	at := slices.IndexFunc(w.Pulls, func(p pull) bool { return p.Number == number })
	if kind == "pulls" {
		if at < 0 {
			return result{}, fmt.Errorf("Not Found (HTTP 404)")
		}
		p := w.Pulls[at]
		switch rest {
		case "":
			return one(p.full()), nil
		case "commits":
			return list(p.commits()...), nil
		case "files":
			return list(object{"filename": "docs/guide.md", "status": "modified", "additions": p.Additions, "deletions": p.Deletions, "changes": p.Additions + p.Deletions}), nil
		case "reviews", "comments":
			return list(), nil
		}
		return result{}, unknown
	}
	if kind != "issues" {
		return result{}, unknown
	}
	// Every pull request is an issue too.
	var found object
	var labels []string
	if at >= 0 {
		found, labels = w.Pulls[at].asIssue(), w.Pulls[at].Labels
	}
	for _, i := range w.Issues {
		if i.Number == number {
			found = i.json()
		}
	}
	if found == nil {
		return result{}, fmt.Errorf("Not Found (HTTP 404)")
	}
	switch rest {
	case "":
		return one(found), nil
	case "labels":
		return list(labelObjects(labels)...), nil
	case "events", "timeline":
		var events []object
		for _, label := range labels {
			events = append(events, object{"event": "labeled", "label": object{"name": label}, "created_at": found["created_at"]})
		}
		return list(events...), nil
	case "comments":
		return list(), nil
	}
	return result{}, unknown
}

// knownQuery refuses a query parameter that the fake would ignore. Ignoring
// one in silence would give an answer that the real GitHub would not give.
func knownQuery(query url.Values, known ...string) error {
	for key := range query {
		if key != "per_page" && key != "page" && !slices.Contains(known, key) {
			return fmt.Errorf("the fake does not know the query parameter %q here", key)
		}
	}
	return nil
}

// inState reports whether an item belongs in a list for the given state.
// GitHub lists open items when no state is given.
func inState(item object, state string) bool {
	return state == "all" || item["state"] == state || (state == "" && item["state"] == "open")
}

// sorted puts a list in the order that was asked for: by the time of opening,
// or by the last change, newest first unless the direction is "asc".
func sorted(items []object, query url.Values, direction string) []object {
	key := "created_at"
	if query.Get("sort") == "updated" {
		key = "updated_at"
	}
	// Times in this form sort in the order of their text.
	slices.SortStableFunc(items, func(a, b object) int {
		order := strings.Compare(a[key].(string), b[key].(string))
		if query.Get(direction) != "asc" {
			order = -order
		}
		return order
	})
	return items
}

func (w world) listPulls(query url.Values) (result, error) {
	if err := knownQuery(query, "state", "base", "sort", "direction"); err != nil {
		return result{}, err
	}
	var items []object
	for _, p := range w.Pulls {
		if item := p.summary(); inState(item, query.Get("state")) && (query.Get("base") == "" || query.Get("base") == "main") {
			items = append(items, item)
		}
	}
	return list(sorted(items, query, "direction")...), nil
}

// issueObjects returns every issue and every pull request as an issue.
func (w world) issueObjects() []object {
	var items []object
	for _, i := range w.Issues {
		items = append(items, i.json())
	}
	for _, p := range w.Pulls {
		items = append(items, p.asIssue())
	}
	return items
}

func (w world) listIssues(query url.Values) (result, error) {
	if err := knownQuery(query, "state", "sort", "direction"); err != nil {
		return result{}, err
	}
	var items []object
	for _, item := range w.issueObjects() {
		if inState(item, query.Get("state")) {
			items = append(items, item)
		}
	}
	return list(sorted(items, query, "direction")...), nil
}

// search knows the few words that find merged pull requests or issues.
func (w world) search(q string) (result, error) {
	items := w.issueObjects()
	for _, word := range strings.Fields(q) {
		var keep func(object) bool
		isPull := func(o object) bool { return o["pull_request"] != nil }
		switch strings.ToLower(word) {
		case strings.ToLower("repo:" + repoOwner + "/" + repoName), "base:main":
			continue
		case "is:pr", "type:pr", "is:pull-request":
			keep = isPull
		case "is:issue", "type:issue":
			keep = func(o object) bool { return !isPull(o) }
		case "is:merged":
			keep = func(o object) bool { return isPull(o) && o["pull_request"].(object)["merged_at"] != nil }
		case "is:closed", "state:closed":
			keep = func(o object) bool { return o["state"] == "closed" }
		default:
			return result{}, fmt.Errorf("the fake does not know the search word %q", word)
		}
		items = slices.DeleteFunc(items, func(o object) bool { return !keep(o) })
	}
	return wrapped("items", sorted(items, url.Values{}, "order")), nil
}

// listCommits returns the squash commits on main, newest first.
func (w world) listCommits(query url.Values) (result, error) {
	if err := knownQuery(query, "sha"); err != nil {
		return result{}, err
	}
	if ref := query.Get("sha"); ref != "" && ref != "main" {
		return result{}, fmt.Errorf("the fake lists commits on main only")
	}
	var items []object
	for _, p := range w.Pulls {
		if p.Merged {
			items = append(items, commitObject(p.mergeSHA(), fmt.Sprintf("%s (#%d)", p.Title, p.Number), p.ClosedAt))
		}
	}
	slices.Reverse(items)
	return list(items...), nil
}

// commit answers the requests under commits/<sha>.
func (w world) commit(sha, rest string, query url.Values) (result, error) {
	if err := knownQuery(query, "check_name", "filter", "status"); err != nil {
		return result{}, err
	}
	var runs, commits, pulls []object
	for _, p := range w.Pulls {
		for _, c := range p.commits() {
			if c["sha"] == sha {
				commits, pulls = append(commits, c), append(pulls, p.summary())
			}
		}
		if p.mergeSHA() == sha {
			commits, pulls = append(commits, commitObject(sha, p.Title, p.ClosedAt)), append(pulls, p.summary())
		}
		for _, r := range p.allRuns() {
			if r.sha == sha && (query.Get("check_name") == "" || query.Get("check_name") == "check") {
				runs = append(runs, r.checkRun())
			}
		}
	}
	if len(commits) == 0 {
		return result{}, fmt.Errorf("No commit found for SHA: %s (HTTP 422)", sha)
	}
	switch rest {
	case "":
		return one(commits[0]), nil
	case "check-runs":
		return wrapped("check_runs", runs), nil
	case "pulls":
		return list(pulls...), nil
	case "status":
		// GitHub Actions reports through check runs and never sets one of these.
		return one(object{"state": "pending", "sha": sha, "total_count": 0, "statuses": []object{}}), nil
	}
	return result{}, fmt.Errorf("the fake does not know this request")
}

// actions answers the requests under actions/.
func (w world) actions(parts []string, query url.Values) (result, error) {
	unknown := fmt.Errorf("the fake does not know this request")
	var all []oneRun
	for _, p := range w.Pulls {
		all = append(all, p.allRuns()...)
	}
	path := strings.Join(parts, "/")
	if path == "runs" || path == "workflows/ci.yml/runs" {
		if err := knownQuery(query, "branch", "event", "head_sha", "status"); err != nil {
			return result{}, err
		}
		var items []object
		for _, r := range all {
			run := r.workflowRun()
			matches := true
			for key, field := range map[string]string{"branch": "head_branch", "event": "event", "head_sha": "head_sha"} {
				want := query.Get(key)
				matches = matches && (want == "" || run[field] == want)
			}
			// status may name a status or a conclusion.
			if want := query.Get("status"); want != "" && run["status"] != want && run["conclusion"] != want {
				matches = false
			}
			if matches {
				items = append(items, run)
			}
		}
		return wrapped("workflow_runs", sorted(items, url.Values{}, "direction")), nil
	}
	if err := knownQuery(query, "filter"); err != nil {
		return result{}, err
	}
	// What is left is runs/<id>, runs/<id>/jobs and jobs/<id>.
	if len(parts) < 2 {
		return result{}, unknown
	}
	for _, r := range all {
		if strconv.Itoa(r.id) != parts[1] {
			continue
		}
		switch parts[0] + "/" + strings.Join(parts[2:], "/") {
		case "runs/", "runs/attempts/1":
			return one(r.workflowRun()), nil
		case "runs/jobs", "runs/attempts/1/jobs":
			return wrapped("jobs", []object{r.job()}), nil
		case "jobs/":
			return one(r.job()), nil
		}
	}
	return result{}, unknown
}

// The rest of the file turns the made-up facts into the objects that GitHub
// sends. Only fields that a program could want here are filled in.

func (i issue) json() object {
	return object{
		"number": i.Number, "title": i.Title, "state": "closed", "body": "",
		"created_at": i.OpenedAt, "updated_at": i.OpenedAt, "closed_at": i.OpenedAt,
		"labels": []object{}, "user": user(), "comments": 0,
	}
}

func user() object { return object{"login": repoOwner, "type": "User"} }

func labelObjects(names []string) []object {
	labels := []object{}
	for _, name := range names {
		labels = append(labels, object{"name": name})
	}
	return labels
}

// orNull returns null for an empty text, as GitHub sends for a missing time.
func orNull(text string) any {
	if text == "" {
		return nil
	}
	return text
}

func (p pull) branch() string   { return fmt.Sprintf("feat/%d-example", p.Number) }
func (p pull) mergeSHA() string { return fmt.Sprintf("%040x", p.Number*1000+999) }

// common holds the fields that a pull request has both in a list of pull
// requests and in a list of issues.
func (p pull) common() object {
	state, updated := "closed", p.ClosedAt
	if p.ClosedAt == "" {
		state, updated = "open", p.OpenedAt
	}
	var body any // nil becomes null
	if p.Body != nil {
		body = *p.Body
	}
	return object{
		"number": p.Number, "title": p.Title, "body": body, "state": state,
		"created_at": p.OpenedAt, "updated_at": updated, "closed_at": orNull(p.ClosedAt),
		"labels": labelObjects(p.Labels), "user": user(), "draft": false,
	}
}

func (p pull) mergedAt() any {
	if !p.Merged {
		return nil
	}
	return p.ClosedAt
}

// summary is a pull request as it stands in a list.
func (p pull) summary() object {
	o := p.common()
	commits := p.commits()
	o["merged_at"] = p.mergedAt()
	o["merge_commit_sha"] = p.mergeSHA()
	o["head"] = object{"ref": p.branch(), "sha": commits[len(commits)-1]["sha"]}
	o["base"] = object{"ref": "main", "sha": fmt.Sprintf("%040x", p.Number*1000+998)}
	return o
}

// full is a pull request asked for by its number. It knows more.
func (p pull) full() object {
	o := p.summary()
	o["merged"] = p.Merged
	o["merged_by"] = nil
	if p.Merged {
		o["merged_by"] = user()
	}
	o["additions"], o["deletions"] = p.Additions, p.Deletions
	o["changed_files"], o["commits"], o["comments"] = 1, len(p.commits()), 0
	return o
}

func (p pull) asIssue() object {
	o := p.common()
	o["pull_request"] = object{"merged_at": p.mergedAt()}
	return o
}

// commits returns the commits of the pull request, oldest first. The first
// push held two commits, and CI ran only on the second, as it does in real
// life. Every later push held one.
func (p pull) commits() []object {
	commits := []object{commitObject(fmt.Sprintf("%040x", p.Number*1000), "test: add the tests", p.OpenedAt)}
	for n := range max(len(p.Runs), 1) {
		commits = append(commits, commitObject(p.pushSHA(n), fmt.Sprintf("feat: push %d", n+1), p.OpenedAt))
	}
	return commits
}

func (p pull) pushSHA(n int) string { return fmt.Sprintf("%040x", p.Number*1000+n+1) }

func commitObject(sha, message, date string) object {
	person := object{"name": "Claude", "date": date}
	return object{"sha": sha, "commit": object{"message": message, "author": person, "committer": person}}
}

// oneRun is a run of CI with everything needed to describe it.
type oneRun struct {
	ciRun
	id     int
	sha    string
	branch string
	event  string
	queued time.Time
}

// allRuns returns the runs on the pull request, and the run on main after the
// merge. That last one is no part of the pull request. It takes 97 seconds,
// so a program that mixes it in gives a number that no test expects.
func (p pull) allRuns() []oneRun {
	if len(p.Runs) == 0 {
		return nil
	}
	var runs []oneRun
	for n, r := range p.Runs {
		queued := parseTime(p.OpenedAt).Add(time.Duration(n) * 10 * time.Minute)
		runs = append(runs, oneRun{r, p.Number*1000 + n + 1, p.pushSHA(n), p.branch(), "pull_request", queued})
	}
	if p.Merged {
		runs = append(runs, oneRun{ciRun{true, 97}, p.Number*1000 + 999, p.mergeSHA(), "main", "push", parseTime(p.ClosedAt)})
	}
	return runs
}

// parseTime reads a time that the tests wrote, so a mistake is a bug here.
func parseTime(text string) time.Time {
	t, err := time.Parse(time.RFC3339, text)
	if err != nil {
		panic(err)
	}
	return t
}

// times returns when the job was made, when it started and when it ended.
func (r oneRun) times() (created, started, ended string) {
	start := r.queued.Add(queueSeconds * time.Second)
	end := start.Add(time.Duration(r.Seconds) * time.Second)
	return r.queued.Format(time.RFC3339), start.Format(time.RFC3339), end.Format(time.RFC3339)
}

func (r oneRun) conclusion() string {
	if r.Passed {
		return "success"
	}
	return "failure"
}

func (r oneRun) workflowRun() object {
	created, _, ended := r.times()
	return object{
		"id": r.id, "name": "CI", "path": ".github/workflows/ci.yml", "event": r.event,
		"head_branch": r.branch, "head_sha": r.sha, "status": "completed", "conclusion": r.conclusion(),
		"created_at": created, "run_started_at": created, "updated_at": ended,
		"run_attempt": 1, "run_number": r.id,
		// GitHub empties this list once the branch is gone.
		"pull_requests": []object{},
	}
}

func (r oneRun) job() object {
	created, started, ended := r.times()
	return object{
		"id": r.id, "run_id": r.id, "run_attempt": 1, "name": "check", "workflow_name": "CI",
		"head_branch": r.branch, "head_sha": r.sha, "status": "completed", "conclusion": r.conclusion(),
		"created_at": created, "started_at": started, "completed_at": ended, "steps": []object{},
	}
}

func (r oneRun) checkRun() object {
	_, started, ended := r.times()
	return object{
		"id": r.id, "name": "check", "head_sha": r.sha, "status": "completed", "conclusion": r.conclusion(),
		"started_at": started, "completed_at": ended,
		"app": object{"id": 15368, "slug": "github-actions"},
	}
}
