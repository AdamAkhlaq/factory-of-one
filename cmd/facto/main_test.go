// Acceptance tests for issue #1, criteria 2 and 3, run against the real
// program. They prove that main passes its arguments to cli.Run and turns the
// result into the process exit code.
//
// The issue words criterion 2 as `go run ./cmd/facto version`. `go run` builds
// the program and then runs it, but it reports any failing exit code as 1. So
// this test builds the binary once and runs it directly, to see the real code.
package main_test

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestFactoBinary(t *testing.T) {
	t.Parallel()

	// Tests run with the package directory as the working directory, so "."
	// is cmd/facto. t.TempDir is deleted when this test and its subtests end.
	bin := filepath.Join(t.TempDir(), "facto")
	build := exec.Command("go", "build", "-o", bin, ".")
	// GOPROXY=off makes the build fail loudly if it ever needs the network.
	build.Env = append(os.Environ(), "GOPROXY=off")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("go build failed: %v\n%s", err, out)
	}

	tests := []struct {
		name       string
		args       []string
		wantCode   int
		wantStdout string // exact text
		wantStderr string // text that must appear; "" means stderr must be empty
	}{
		{"version", []string{"version"}, 0, "facto dev\n", ""},
		{"no arguments", nil, 2, "", "version"},
		{"unknown command", []string{"bogus"}, 2, "", "version"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			var stdout, stderr bytes.Buffer
			cmd := exec.Command(bin, tc.args...)
			cmd.Stdout, cmd.Stderr = &stdout, &stderr
			err := cmd.Run()

			// A non-zero exit comes back as an *exec.ExitError. errors.As
			// checks for that type and gives access to the exit code.
			code := 0
			var exitErr *exec.ExitError
			if errors.As(err, &exitErr) {
				code = exitErr.ExitCode()
			} else if err != nil {
				t.Fatalf("could not run the binary: %v", err)
			}

			if code != tc.wantCode {
				t.Errorf("exit code = %d, want %d", code, tc.wantCode)
			}
			if got := stdout.String(); got != tc.wantStdout {
				t.Errorf("stdout = %q, want %q", got, tc.wantStdout)
			}
			got := stderr.String()
			if tc.wantStderr == "" && got != "" {
				t.Errorf("stderr = %q, want nothing", got)
			}
			if !strings.Contains(got, tc.wantStderr) {
				t.Errorf("stderr = %q, want it to name %q", got, tc.wantStderr)
			}
		})
	}
}
