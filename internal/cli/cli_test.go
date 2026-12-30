// Acceptance tests for issue #1, criteria 2 and 3: the behaviour of
// `facto version` and of bad input, tested through cli.Run.
//
// The package name ends in _test. Go calls this an external test package: it
// can only use what internal/cli exports, just as cmd/facto does.
package cli_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/AdamAkhlaq/factory-of-one/internal/cli"
)

// Criterion 2: `facto version` prints exactly "facto dev" and a newline to
// standard output, nothing to standard error, and exits with code 0.
func TestRunVersion(t *testing.T) {
	t.Parallel() // lets this test run at the same time as the others

	// A bytes.Buffer is an in-memory io.Writer, so the test can read back
	// whatever Run wrote.
	var stdout, stderr bytes.Buffer
	code := cli.Run([]string{"version"}, &stdout, &stderr)

	if code != 0 {
		t.Errorf("exit code = %d, want 0", code)
	}
	if got := stdout.String(); got != "facto dev\n" {
		t.Errorf("stdout = %q, want %q", got, "facto dev\n")
	}
	if got := stderr.String(); got != "" {
		t.Errorf("stderr = %q, want nothing", got)
	}
}

// Criterion 3: no arguments, or an unknown command, prints a usage message
// that names `version` to standard error, nothing to standard output, and
// exits with code 2.
func TestRunBadInput(t *testing.T) {
	t.Parallel()

	// A table-driven test: one row per case, and one loop that checks them all.
	tests := []struct {
		name string
		args []string
	}{
		{"no arguments, nil slice", nil},
		{"no arguments, empty slice", []string{}},
		{"unknown command", []string{"bogus"}},
		{"near miss of a real command", []string{"versions"}},
		{"empty string as the command", []string{""}},
		{"unknown command followed by a real one", []string{"bogus", "version"}},
	}
	for _, tc := range tests {
		// t.Run makes each row a subtest with its own name and result.
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			var stdout, stderr bytes.Buffer
			code := cli.Run(tc.args, &stdout, &stderr)

			if code != 2 {
				t.Errorf("exit code = %d, want 2", code)
			}
			if got := stdout.String(); got != "" {
				t.Errorf("stdout = %q, want nothing", got)
			}
			if got := stderr.String(); !strings.Contains(got, "version") {
				t.Errorf("stderr = %q, want a usage message that names the version command", got)
			}
		})
	}
}
