// Package cli is the facto command line: it reads the arguments, runs the
// command they name and reports an exit code.
package cli

import (
	"fmt"
	"io"
)

// version is what `facto version` reports. Every build says "dev" until the
// release process exists and decides how a real version is set.
const version = "dev"

const usage = `Usage: facto <command>

Commands:
  version   print the version of facto
`

// Exit codes. 2 is the usual code for "the command was typed wrongly".
const (
	exitOK    = 0
	exitUsage = 2
)

// Run runs one facto command and returns the exit code for the process.
//
// args are the command line arguments without the program name. Run writes to
// stdout and stderr instead of using os.Stdout and os.Stderr directly. An
// io.Writer is anything that can be written to, so a test can pass in a
// buffer and read back what was printed.
func Run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stderr, usage)
		return exitUsage
	}
	switch args[0] {
	case "version":
		if len(args) > 1 {
			fmt.Fprintf(stderr, "facto: version takes no arguments\n\n%s", usage)
			return exitUsage
		}
		fmt.Fprintf(stdout, "facto %s\n", version)
		return exitOK
	default:
		// %q prints the text in quotes, so an empty command is still visible.
		fmt.Fprintf(stderr, "facto: unknown command %q\n\n%s", args[0], usage)
		return exitUsage
	}
}
