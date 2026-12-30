// Acceptance tests for issue #1, criterion 5 as amended: how scripts/check
// works out which files changed.
//
// The changed files are the difference between a base commit and the working
// tree. The amendment gives the rules for finding the base, in this order:
//
//  1. CHECK_BASE, if it is set. If it is not a commit, there is no base.
//  2. Otherwise the merge base with origin/main, if that ref exists.
//  3. Otherwise the first parent, if the current commit is a merge commit that
//     a ref under refs/remotes/pull/ points at. GitHub Actions checks out a
//     pull request that way.
//  4. Otherwise there is no base, and every step runs.
//
// Most tests here build a small history in which the right base and a wrong
// one give different answers. See fastFixture and fullFixture in
// check_test.go for how a test tells the two paths of the check apart.
//
// No test needs a real remote. `git update-ref` writes a ref directly, so a
// test can make origin/main or a pull request ref point at any commit.
package scripts_test

import "testing"

// The refs that rules 2 and 3 look at. In `git` commands the first is also
// known by its short name, origin/main.
const (
	originMainRef = "refs/remotes/origin/main"
	pullMergeRef  = "refs/remotes/pull/7/merge"
)

// commitDocsChange commits a change that is docs-only. It returns the commit.
func (r *repo) commitDocsChange() string {
	r.t.Helper()
	r.write("docs/guide.md", "A better guide.\n")
	return r.commit("docs change")
}

// commitGoChange commits a change to a Go file. It returns the commit.
func (r *repo) commitGoChange() string {
	r.t.Helper()
	r.write("internal/thing/thing.go", "package thing\n\n// Double doubles n.\nfunc Double(n int) int { return n + n }\n")
	return r.commit("go change")
}

// pullRequestMerge builds the history that GitHub makes for a pull request,
// and leaves the repo on the merge commit, which it returns:
//
//	base --- onMain ------- merge    (first parent: onMain)
//	    \                  /
//	     `---- onPR ------'          (second parent: onPR)
//
// onMain and onPR are called to make one commit each. A caller passes
// methods, such as r.commitGoChange with no brackets after it: Go then hands
// over the method itself, still tied to r, instead of calling it. The merge
// commit is checked out "detached", which means no branch is checked out, as
// in CI.
func (r *repo) pullRequestMerge(onMain, onPR func() string) string {
	r.t.Helper()
	onMain()
	r.git("checkout", "--quiet", "-b", "pr", r.base)
	onPR()
	r.git("checkout", "--quiet", "--detach", "main")
	// --no-ff forces a merge commit even where git could just move forward.
	r.git("merge", "--quiet", "--no-ff", "--message", "Merge pr into main", "pr")
	return r.git("rev-parse", "HEAD")
}

// Rule 1: CHECK_BASE names the base, and it comes before origin/main.
func TestCheckBaseFromCheckBase(t *testing.T) {
	t.Parallel()

	t.Run("CHECK_BASE is used, not origin/main, and the change is docs-only", func(t *testing.T) {
		t.Parallel()
		r := newRepo(t, fastFixture())
		r.git("update-ref", originMainRef, r.base)
		afterGo := r.commitGoChange()
		r.commitDocsChange()
		// From origin/main the Go file changed too. From CHECK_BASE only the
		// docs file did.
		r.wantFastPath(r.check("CHECK_BASE=" + afterGo))
	})

	t.Run("CHECK_BASE is used, not origin/main, and the change holds Go", func(t *testing.T) {
		t.Parallel()
		r := newRepo(t, fullFixture())
		afterGo := r.commitGoChange()
		r.git("update-ref", originMainRef, afterGo)
		r.commitDocsChange()
		// From origin/main only the docs file changed. From CHECK_BASE the Go
		// file changed too.
		r.wantFullCheck(r.check("CHECK_BASE=" + r.base))
	})

	t.Run("CHECK_BASE is not a commit, so the changed files cannot be worked out", func(t *testing.T) {
		t.Parallel()
		r := newRepo(t, fullFixture())
		// origin/main is there and would give a docs-only change. The check
		// must not fall back to it.
		r.git("update-ref", originMainRef, r.base)
		r.commitDocsChange()
		r.wantFullCheck(r.check("CHECK_BASE=no-such-commit"))
	})
}

// Rule 2: with no CHECK_BASE, the base is the merge base with origin/main.
// That is the commit where the current work left origin/main.
func TestCheckBaseFromOriginMain(t *testing.T) {
	t.Parallel()

	t.Run("a docs commit on top of origin/main", func(t *testing.T) {
		t.Parallel()
		r := newRepo(t, fastFixture())
		r.git("update-ref", originMainRef, r.base)
		r.commitDocsChange()
		r.wantFastPath(r.check())
	})

	t.Run("every commit since origin/main counts, not only the last", func(t *testing.T) {
		t.Parallel()
		r := newRepo(t, fullFixture())
		r.git("update-ref", originMainRef, r.base)
		r.commitGoChange()
		r.commitDocsChange()
		r.wantFullCheck(r.check())
	})

	t.Run("the base is the merge base, not the tip of origin/main", func(t *testing.T) {
		t.Parallel()
		r := newRepo(t, fastFixture())
		// origin/main has moved on with a Go change since the branch began.
		r.git("update-ref", originMainRef, r.commitGoChange())
		r.git("checkout", "--quiet", "-b", "feature", r.base)
		r.commitDocsChange()
		// Compared with the tip of origin/main, the Go file differs as well.
		// Compared with the merge base, only the docs file changed.
		r.wantFastPath(r.check())
	})

	t.Run("uncommitted docs work on origin/main itself", func(t *testing.T) {
		t.Parallel()
		r := newRepo(t, fastFixture())
		r.git("update-ref", originMainRef, r.base)
		r.write("docs/guide.md", "A better guide.\n")
		r.wantFastPath(r.check())
	})

	t.Run("a new Go file that git does not track yet", func(t *testing.T) {
		t.Parallel()
		r := newRepo(t, fullFixture())
		r.git("update-ref", originMainRef, r.base)
		r.commitDocsChange()
		r.write("internal/thing/extra.go", "package thing\n\n// Extra is new.\nfunc Extra() int { return 1 }\n")
		r.wantFullCheck(r.check())
	})

	t.Run("nothing changed since origin/main, so the list is empty", func(t *testing.T) {
		t.Parallel()
		r := newRepo(t, fullFixture())
		r.git("update-ref", originMainRef, r.base)
		r.wantFullCheck(r.check())
	})

	t.Run("origin/main comes before the pull request rule", func(t *testing.T) {
		t.Parallel()
		r := newRepo(t, fullFixture())
		r.git("update-ref", originMainRef, r.base)
		merge := r.pullRequestMerge(r.commitGoChange, r.commitDocsChange)
		r.git("update-ref", pullMergeRef, merge)
		// From the first parent only the docs file changed. From the merge
		// base with origin/main the Go file changed too.
		r.wantFullCheck(r.check())
	})
}

// Rule 3: with no CHECK_BASE and no origin/main, a merge commit that a ref
// under refs/remotes/pull/ points at is compared with its first parent.
func TestCheckBaseFromPullRequestMerge(t *testing.T) {
	t.Parallel()

	t.Run("a docs-only pull request, while main moved on with Go", func(t *testing.T) {
		t.Parallel()
		r := newRepo(t, fastFixture())
		merge := r.pullRequestMerge(r.commitGoChange, r.commitDocsChange)
		r.git("update-ref", pullMergeRef, merge)
		// From the second parent the Go file differs. From the first parent
		// only the docs file does.
		r.wantFastPath(r.check())
	})

	t.Run("a pull request with Go, while main moved on with docs", func(t *testing.T) {
		t.Parallel()
		r := newRepo(t, fullFixture())
		merge := r.pullRequestMerge(r.commitDocsChange, r.commitGoChange)
		r.git("update-ref", pullMergeRef, merge)
		// From the second parent only the docs file differs. From the first
		// parent the Go file does.
		r.wantFullCheck(r.check())
	})

	t.Run("a merge commit that no pull request ref points at", func(t *testing.T) {
		t.Parallel()
		r := newRepo(t, fullFixture())
		r.pullRequestMerge(r.commitGoChange, r.commitDocsChange)
		r.wantFullCheck(r.check())
	})

	t.Run("a pull request ref that points at another commit", func(t *testing.T) {
		t.Parallel()
		r := newRepo(t, fullFixture())
		r.pullRequestMerge(r.commitGoChange, r.commitDocsChange)
		// The ref points at the pull request's own last commit, not at the
		// merge commit that is checked out.
		r.git("update-ref", "refs/remotes/pull/7/head", "pr")
		r.wantFullCheck(r.check())
	})

	t.Run("a pull request ref that points at a commit with one parent", func(t *testing.T) {
		t.Parallel()
		r := newRepo(t, fullFixture())
		r.git("update-ref", pullMergeRef, r.commitDocsChange())
		// The first parent would give a docs-only change, but the rule only
		// holds for a merge commit.
		r.wantFullCheck(r.check())
	})

	// The same as the first case, but fetched the way the CI workflow does
	// it: into an empty repository, only the pull request's merge ref, and
	// only 2 commits deep. Depth 2 is just enough to hold the merge commit
	// and its parents. The fetch reads from a directory on this machine, so
	// it needs no network.
	t.Run("checked out as GitHub Actions does, 2 commits deep", func(t *testing.T) {
		t.Parallel()
		origin := newRepo(t, fastFixture())
		merge := origin.pullRequestMerge(origin.commitGoChange, origin.commitDocsChange)
		origin.git("update-ref", "refs/pull/7/merge", merge)

		ci := &repo{t: t, dir: t.TempDir(), env: origin.env}
		ci.git("init", "--quiet", "--initial-branch=main")
		// The + lets the fetch overwrite the local ref, as actions/checkout does.
		ci.git("fetch", "--quiet", "--depth=2", "file://"+origin.dir, "+refs/pull/7/merge:"+pullMergeRef)
		ci.git("checkout", "--quiet", "--detach", pullMergeRef)
		ci.wantFastPath(ci.check())
	})
}

// Rule 4: with no CHECK_BASE, no origin/main and no pull request merge, the
// changed files cannot be worked out, so every step runs. The check must not
// guess, for example by comparing with the commit before.
func TestCheckBaseUnknown(t *testing.T) {
	t.Parallel()
	r := newRepo(t, fullFixture())
	r.commitDocsChange()
	r.wantFullCheck(r.check())
}

// Criterion 5, as amended: a moved file counts under both its old and its new
// path. Git reports a move as one change under the new path alone, unless it
// is asked for both.
func TestCheckMovedAndDeletedFiles(t *testing.T) {
	t.Parallel()

	t.Run("a file moved into docs/ from outside it", func(t *testing.T) {
		t.Parallel()
		files := fullFixture()
		files["internal/thing/notes.txt"] = "Some notes about the thing package.\n"
		r := newRepo(t, files)
		r.git("mv", "internal/thing/notes.txt", "docs/notes.txt")
		r.commit("move the notes")
		// The new path is under docs/, but the old path is not.
		r.wantFullCheck(r.check("CHECK_BASE=" + r.base))
	})

	t.Run("a file moved from one place in docs/ to another", func(t *testing.T) {
		t.Parallel()
		r := newRepo(t, fastFixture())
		r.git("mv", "docs/guide.md", "docs/manual.md")
		r.commit("rename the guide")
		r.wantFastPath(r.check("CHECK_BASE=" + r.base))
	})

	// A deleted file is a difference between the base and the working tree,
	// so it is a changed file like any other.
	t.Run("a docs file deleted", func(t *testing.T) {
		t.Parallel()
		r := newRepo(t, fastFixture())
		r.git("rm", "--quiet", "docs/guide.md")
		r.commit("delete the guide")
		r.wantFastPath(r.check("CHECK_BASE=" + r.base))
	})
}
