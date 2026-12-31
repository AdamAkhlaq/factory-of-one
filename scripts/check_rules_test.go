// Acceptance tests for issue #10: the rules step of scripts/check. The
// amendment on the issue says that the step is named "rules", that it runs
// the program in scripts/repocheck from the repo root, that it runs first on
// the full path and first on the docs-only fast path, and that it appears in
// the step timings.
//
// Most tests here swap the real program for a stand-in: a tiny program at the
// same path that does one thing a test can see. That shows when and how the
// check runs the step, whatever the real rules say. The last test puts the
// real program into a throwaway repository and runs it through `make check`.
//
// The helpers and the fixtures are in check_test.go.
package scripts_test

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// markingRules is a stand-in for the program that passes and leaves a file
// named RULES_RAN in the directory it was run from. The file shows that the
// step ran, and where.
const markingRules = `package main

import "os"

func main() {
	if err := os.WriteFile("RULES_RAN", nil, 0o644); err != nil {
		panic(err)
	}
}
`

// failingRules is a stand-in that reports one failure, in the form the real
// program uses, and exits with code 1.
const failingRules = `package main

import (
	"fmt"
	"os"
)

func main() {
	fmt.Println("` + madeUpFailure + `")
	os.Exit(1)
}
`

// madeUpFailure is the line that failingRules prints.
const madeUpFailure = "links: README.md:1: a failure made up by the test"

// withRules returns the fixture with the given program as its rules program.
func withRules(files map[string]string, program string) map[string]string {
	files[rulesMain] = program
	return files
}

// rulesRan reports whether markingRules ran from the root of the repo.
func (r *repo) rulesRan() bool {
	_, err := os.Stat(filepath.Join(r.dir, "RULES_RAN"))
	return err == nil
}

// The rules step runs first on the full path, from the repo root.
//
// The fixture has a format fault, and the check stops at the first failure.
// So the marker can only be there if the rules step ran before format.
func TestCheckRunsRulesFirst(t *testing.T) {
	t.Parallel()
	r := newRepo(t, withRules(fixture(format), markingRules))

	out, code := r.check()
	if code == 0 {
		t.Errorf("exit code = 0, want the format fault to fail the check\n%s", out)
	}
	if !r.rulesRan() {
		t.Errorf("the rules step did not run from the repo root before format\n%s", out)
	}
}

// A failure in the rules step fails the check and stops it, and what the
// program printed reaches the output of the check.
//
// The fixture also breaks vet, tests and build. None of them may leave a
// trace, because the check stopped before it reached them.
func TestCheckStopsWhenRulesFail(t *testing.T) {
	t.Parallel()
	r := newRepo(t, withRules(fixture(vet, tests, build), failingRules))

	out, code := r.check()
	if code == 0 {
		t.Errorf("exit code = 0, want a failure in the rules step to fail the check")
	}
	if !strings.Contains(out, madeUpFailure) {
		t.Errorf("the output does not show the failure that the program printed")
	}
	if strings.Contains(out, vetMessage) {
		t.Errorf("vet ran, want the check to stop at the rules step")
	}
	if r.testsRan() {
		t.Errorf("the tests ran, want the check to stop at the rules step")
	}
	if strings.Contains(out, buildMessage) {
		t.Errorf("build ran, want the check to stop at the rules step")
	}
	if t.Failed() {
		t.Logf("output of the check:\n%s", out)
	}
}

// A failure in the rules step alone fails the check: every other step of
// this fixture is healthy. `make check` hands on the same exit code.
func TestCheckFailsOnRulesAlone(t *testing.T) {
	t.Parallel()
	r := newRepo(t, withRules(fixture(), failingRules))
	if out, code := r.run(nil, "make", "check"); code == 0 {
		t.Errorf("exit code = 0, want a failure in the rules step to fail make check\n%s", out)
	}
}

// The step is named "rules" and has a line in the step timings, on the full
// path and on the docs-only fast path. See hasTiming in check_test.go for
// what counts as a timing.
func TestCheckPrintsRulesTiming(t *testing.T) {
	t.Parallel()
	rulesTiming := `(?i)\brules\b`

	t.Run("on the full path", func(t *testing.T) {
		t.Parallel()
		r := newRepo(t, fixture())
		out, code := r.check()
		if code != 0 {
			t.Fatalf("exit code = %d, want 0\n%s", code, out)
		}
		if !hasTiming(out, rulesTiming) {
			t.Errorf("no line gives the seconds for the rules step\n%s", out)
		}
	})

	t.Run("on the docs-only fast path", func(t *testing.T) {
		t.Parallel()
		r := newRepo(t, fastFixture())
		r.commitDocsChange()
		out, code := r.check("CHECK_BASE=" + r.base)
		r.wantFastPath(out, code)
		if !hasTiming(out, rulesTiming) {
			t.Errorf("no line gives the seconds for the rules step\n%s", out)
		}
	})
}

// The plan: the docs-only fast path still runs the rules step, because links
// and top-level files are exactly what a docs change can break. The step
// runs first there too, before the tests.
func TestCheckDocsOnlyStillRunsRules(t *testing.T) {
	t.Parallel()

	t.Run("the step runs", func(t *testing.T) {
		t.Parallel()
		r := newRepo(t, withRules(fastFixture(), markingRules))
		r.commitDocsChange()
		r.wantFastPath(r.check("CHECK_BASE=" + r.base))
		if !r.rulesRan() {
			t.Errorf("the rules step did not run on a docs-only change")
		}
	})

	// The tests of fastFixture pass. If the check skipped the rules step it
	// would pass, and if it ran the tests first they would leave their marker.
	t.Run("its failure stops the check before the tests", func(t *testing.T) {
		t.Parallel()
		r := newRepo(t, withRules(fastFixture(), failingRules))
		r.commitDocsChange()
		out, code := r.check("CHECK_BASE=" + r.base)
		if code == 0 {
			t.Errorf("exit code = 0, want a failure in the rules step to fail a docs-only check\n%s", out)
		}
		if r.testsRan() {
			t.Errorf("the tests ran, want the rules step to run first and stop the check\n%s", out)
		}
	})
}

// withRealRules returns the fixture with the real program from this
// repository as its rules program. It copies every file below
// scripts/repocheck except the program's own tests and their test data.
func withRealRules(t *testing.T, files map[string]string) map[string]string {
	t.Helper()
	root := repoRoot(t)
	found := false
	// WalkDir calls the function once for every file and directory below
	// the path it is given.
	err := filepath.WalkDir(filepath.Join(root, filepath.FromSlash(rulesDir)), func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if d.Name() == "testdata" {
				return filepath.SkipDir
			}
			return nil
		}
		if strings.HasSuffix(path, "_test.go") {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		files[filepath.ToSlash(rel)] = string(data)
		found = found || strings.HasSuffix(path, ".go")
		return nil
	})
	if err != nil {
		t.Fatalf("could not copy the program from %s: %v", rulesDir, err)
	}
	if !found {
		t.Fatalf("%s holds no Go file, so there is no program to copy", rulesDir)
	}
	return files
}

// The real program, run through `make check` in a throwaway repository. This
// ties the parts together: the Makefile, scripts/check, the program, and the
// facts about a pull request, which reach the program as environment
// variables (criterion 12).
//
// The subtests share one repository and run one after another, so none of
// them calls t.Parallel(). The program is compiled once that way. Each
// subtest reaches the repository through shared.in(t), so that it reports
// through its own t.
func TestMakeCheckAppliesTheRealRules(t *testing.T) {
	t.Parallel()
	shared := newRepo(t, withRealRules(t, fixture()))

	// failureIn matches a failure of one rule, as a whole line of the output.
	failureIn := func(rule string) *regexp.Regexp {
		return regexp.MustCompile(`(?m)^` + regexp.QuoteMeta(rule) + `: \S`)
	}

	// The plan: run locally, the facts about a pull request are not set, so
	// the title and issue-link rules are skipped and the output says so.
	t.Run("passes on a healthy repo and names the rules it skipped", func(t *testing.T) {
		r := shared.in(t)
		out, code := r.run(nil, "make", "check")
		if code != 0 {
			t.Fatalf("exit code = %d, want 0\n%s", code, out)
		}
		for _, rule := range []string{ruleTitle, ruleIssueLink} {
			if !skipLine(rule).MatchString(out) {
				t.Errorf("the output does not say that the %s rule was skipped\n%s", rule, out)
			}
		}
	})

	t.Run("fails on a pull request with a bad title", func(t *testing.T) {
		r := shared.in(t)
		pr := goodPR
		pr.title = "Add the version command"
		out, code := r.run(pr.env(), "make", "check")
		if code == 0 {
			t.Errorf("exit code = 0, want the title rule to fail the check")
		}
		if !failureIn(ruleTitle).MatchString(out) {
			t.Errorf("the output has no line for the title rule\n%s", out)
		}
	})

	// Criterion 12: the title and description are data. Each one here is
	// also a shell command that would create a file, if anything between
	// make and the program ever handed it to a shell. The title still
	// follows the title rule, and the description still links an issue, so
	// the check passes when both are only read.
	t.Run("passes on a good pull request, whose title and description are only data", func(t *testing.T) {
		r := shared.in(t)
		proof := filepath.Join(t.TempDir(), "RAN_AS_A_COMMAND")
		pr := goodPR
		pr.title = "feat: $(touch " + proof + ") `touch " + proof + "`; touch " + proof
		pr.body = "Closes #10\n\"; touch " + proof + "; echo \"\n$(touch " + proof + ")\n"
		out, code := r.run(pr.env(), "make", "check")
		if code != 0 {
			t.Errorf("exit code = %d, want 0: the title and the description follow the rules\n%s", code, out)
		}
		if skipLine(ruleTitle).MatchString(out) {
			t.Errorf("the title rule was skipped, so PR_TITLE did not reach the program\n%s", out)
		}
		if _, err := os.Stat(proof); err == nil {
			t.Errorf("the title or the description was run as a shell command\n%s", out)
		}
	})

	// This one changes the repository, so it comes last. The change is
	// docs-only, and the link in it is broken.
	t.Run("fails on a docs-only change with a broken link", func(t *testing.T) {
		r := shared.in(t)
		// Remove the marker that the fixture's test left in the runs above.
		if err := os.RemoveAll(filepath.Join(r.dir, "internal", "thing", "TEST_RAN")); err != nil {
			t.Fatal(err)
		}
		r.write("docs/guide.md", "A guide.\n\nSee [the manual](manual.md).\n")
		r.commit("docs change with a broken link")

		out, code := r.run([]string{"CHECK_BASE=" + r.base}, "make", "check")
		if code == 0 {
			t.Errorf("exit code = 0, want the broken link to fail the check")
		}
		if !strings.Contains(out, "links: docs/guide.md:3: ") {
			t.Errorf("the output does not name the rule, the file and the line: links: docs/guide.md:3: ...\n%s", out)
		}
		if r.testsRan() {
			t.Errorf("the tests ran, want the check to stop at the rules step\n%s", out)
		}
	})
}
