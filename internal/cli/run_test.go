// A builder's test, for behaviour the issue leaves open: `version` followed
// by anything else is a usage error. Being strict now means that giving those
// extra arguments a meaning later cannot break anyone.
package cli_test

import (
	"bytes"
	"testing"

	"github.com/AdamAkhlaq/factory-of-one/internal/cli"
)

func TestRunVersionRejectsExtraArguments(t *testing.T) {
	t.Parallel()

	var stdout, stderr bytes.Buffer
	code := cli.Run([]string{"version", "extra"}, &stdout, &stderr)

	if code != 2 {
		t.Errorf("exit code = %d, want 2", code)
	}
	if stdout.Len() != 0 {
		t.Errorf("stdout = %q, want nothing", stdout.String())
	}
	if stderr.Len() == 0 {
		t.Errorf("stderr is empty, want a usage message")
	}
}
