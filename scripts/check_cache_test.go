// Acceptance tests for issue #53, criteria 9 and 10, which amendment 1 added:
// what `make check` takes from Go's build cache, and what the throwaway
// repositories of these tests put into it. Criteria 1 to 5 are about the cache
// in the CI workflow, and have their tests in ci_cache_test.go.
//
// The build cache holds two kinds of things. Compiled code is safe to use
// again, because Go knows every file that went into it. A stored test result
// is not: Go sees only the files that the test opens itself, and not the files
// that a program started by the test reads.
//
// The helpers and the fixtures are in check_test.go.
package scripts_test

import (
	"strings"
	"testing"
)

// hiddenReadTest is a test for the fixture that reads docs/guide.md through
// another program, cat. Go cannot see that the result depends on the file, so
// after an edit it still offers the stored pass. The test in cmd/facto has the
// same blind spot, because it starts `go build`.
const hiddenReadTest = `package guide

import (
	"os/exec"
	"strings"
	"testing"
)

func TestGuideThroughCat(t *testing.T) {
	t.Parallel()
	guide, err := exec.Command("cat", "../../docs/guide.md").Output()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(string(guide), "A guide.") {
		t.Fatal("` + hiddenReadMessage + `")
	}
}
`

// hiddenReadMessage is what hiddenReadTest prints when it fails.
const hiddenReadMessage = "cat shows that the guide has changed"

// Criterion 9: `make check` runs every test again each time, also for a
// docs-only change. The first run passes, and Go may store that result. Then
// the guide changes in a way that only a real run of the test can notice.
func TestCheckNeverUsesStoredTestResult(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name     string
		docsOnly bool
	}{
		{"when every step runs", false},
		{"on a docs-only change", true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			files := fixture()
			// The fixture's own test leaves a new file behind, and then the
			// second run would no longer see a docs-only change.
			delete(files, "internal/thing/thing_test.go")
			files["internal/guide/guide_test.go"] = hiddenReadTest
			r := newRepo(t, files)

			// With no base the changed files cannot be worked out, so every
			// step runs. With one, only the guide has changed.
			var env []string
			if tc.docsOnly {
				env = []string{"CHECK_BASE=" + r.base}
			}

			// check runs `make check` and makes sure that it took the path
			// this case is about.
			check := func() (string, int) {
				t.Helper()
				out, code := r.run(env, "make", "check")
				if got := skipSaid.MatchString(out); got != tc.docsOnly {
					t.Fatalf("the check said that it skipped steps = %v, want %v\n%s", got, tc.docsOnly, out)
				}
				return out, code
			}

			r.write("docs/guide.md", "A guide. It is still right.\n")
			if out, code := check(); code != 0 {
				t.Fatalf("first run: exit code = %d, want 0\n%s", code, out)
			}

			r.write("docs/guide.md", "Something else.\n")
			out, code := check()
			if code == 0 {
				t.Errorf("second run: exit code = 0, so a stored test result was used; want the test to run again and fail\n%s", out)
			} else if !strings.Contains(out, hiddenReadMessage) {
				t.Errorf("second run: the check failed, but not in the test that should fail\n%s", out)
			}
		})
	}
}

// Criterion 10: building the same content in another directory uses what is
// already in the build cache, so the throwaway repositories do not fill it.
//
// Go files compiled code under an ID made from everything that went into it.
// The same ID means that Go finds the earlier result, and a new ID means that
// it compiles again and stores one more copy. So this test compares the IDs in
// two repositories. Counting files in the cache would not work, because the
// tests that run side by side with this one add to it too.
func TestThrowawayReposShareTheBuildCache(t *testing.T) {
	t.Parallel()

	buildIDs := func(r *repo) string {
		t.Helper()
		// -export compiles the packages, and -test adds their tests.
		out, code := r.run(nil, "go", "list", "-export", "-test", "-f", "{{.ImportPath}} {{.BuildID}}", "./...")
		if code != 0 {
			t.Fatalf("go list failed:\n%s", out)
		}
		return out
	}

	one, two := newRepo(t, fixture()), newRepo(t, fixture())
	// The commits differ as well, as they do between two runs of the tests. Go
	// can write the commit into a program, and that alone gives a new ID.
	two.commitDocsChange()

	first, second := buildIDs(one), buildIDs(two)
	// Without this, two empty lists would count as equal.
	if !strings.Contains(first, "example.com/fixture/cmd/facto ") {
		t.Fatalf("go list does not name the fixture's program:\n%s", first)
	}
	if first != second {
		t.Errorf("the same Go files get other build IDs in another directory, so Go compiles and stores them again\nfirst:\n%s\nsecond:\n%s", first, second)
	}
}
