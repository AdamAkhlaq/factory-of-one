// Command facto is the command line for factory-of-one.
//
// main stays this small on purpose. All behaviour lives in internal/cli, where
// tests can call it directly without starting a new process.
package main

import (
	"os"

	"github.com/AdamAkhlaq/factory-of-one/internal/cli"
)

func main() {
	// os.Args[0] is the program's own name, so the commands start at index 1.
	os.Exit(cli.Run(os.Args[1:], os.Stdout, os.Stderr))
}
