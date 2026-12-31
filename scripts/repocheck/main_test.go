package main

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// The builder's own tests for how the links rule reads Markdown. They cover
// the cases that review found, and they call the functions directly. The
// acceptance tests in scripts/ run the whole program instead.

// linkFailures writes the given files into a throwaway directory, runs the
// text rules on one of them, and returns the lines that were reported.
func linkFailures(t *testing.T, files map[string]string, file string) []string {
	t.Helper()
	root := t.TempDir()
	for name, content := range files {
		full := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	// A bytes.Buffer collects what the report prints, in memory.
	var out bytes.Buffer
	rep := &report{out: &out}
	checkText(rep, root, file, []byte(files[file]))
	if out.Len() == 0 {
		return nil
	}
	return strings.Split(strings.TrimRight(out.String(), "\n"), "\n")
}

func TestLinksRefused(t *testing.T) {
	t.Parallel()
	// Each case is one line of Markdown with a link to a missing file. A
	// table of cases like this is the usual way to test many inputs in Go.
	cases := map[string]string{
		"link around an image":       "[![diagram](docs/a.svg)](docs/missing.md)",
		"brackets in the text":       "[see [x] here](docs/missing.md)",
		"title in single quotes":     "[t](docs/missing.md 'title')",
		"title in double quotes":     `[t](docs/missing.md "title")`,
		"angle brackets and a space": "[t](<docs/missing file.md>)",
		"after inline code":          "Use `x` and see [t](docs/missing.md).",
		"second link on the line":    "[ok](docs/a.svg) and [t](docs/missing.md)",
		"line starts with code":      "```go``` is the language\n\n[t](docs/missing.md)",
		"after a closed fence":       "````\n```\n[in](gone.md)\n```\n````\n\n[t](docs/missing.md)",
	}
	for name, markdown := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			got := linkFailures(t, map[string]string{"README.md": markdown + "\n", "docs/a.svg": "<svg/>\n"}, "README.md")
			if len(got) != 1 || !strings.HasPrefix(got[0], "links: README.md:") {
				t.Errorf("failures = %q, want exactly one links failure", got)
			}
		})
	}
}

func TestLinksAllowed(t *testing.T) {
	t.Parallel()
	cases := map[string]string{
		"existing file":              "[t](docs/a.svg)",
		"link around an image":       "[![diagram](docs/a.svg)](docs/a.svg)",
		"inline code, one backtick":  "`[t](gone.md)`",
		"inline code, two backticks": "`` [t](gone.md) and a ` mark ``",
		"fenced block":               "```md\n[t](gone.md)\n```",
		"tilde fence":                "~~~\n[t](gone.md)\n~~~",
		"nested fence":               "````md\n```\n[t](gone.md)\n```\n[u](gone.md)\n````",
		"website":                    "[t](https://example.com/gone.md)",
		"address without a scheme":   "[t](//example.com/gone.md)",
		"mail":                       "[t](mailto:someone@example.com)",
		"anchor only":                "[t](#heading)",
		"anchor on a file":           "[t](docs/a.svg#part)",
		"space written as a code":    "[t](docs/my%20file.md)",
		"from the repo root":         "[t](/docs/a.svg)",
		"a directory":                "[t](docs)",
	}
	for name, markdown := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			files := map[string]string{"README.md": markdown + "\n", "docs/a.svg": "<svg/>\n", "docs/my file.md": "# x\n"}
			if got := linkFailures(t, files, "README.md"); len(got) != 0 {
				t.Errorf("failures = %q, want none", got)
			}
		})
	}
}

// A link to a file that exists, but outside the repo, is refused. The repo
// is a directory inside the throwaway one, and the file sits beside it.
func TestLinksOutsideTheRepo(t *testing.T) {
	t.Parallel()
	parent := t.TempDir()
	root := filepath.Join(parent, "repo")
	if err := os.Mkdir(root, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(parent, "outside.md"), []byte("# outside\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	checkText(&report{out: &out}, root, "README.md", []byte("[t](../outside.md)\n"))
	if got := out.String(); !strings.HasPrefix(got, "links: README.md:1: ") || !strings.Contains(got, "outside the repo") {
		t.Errorf("output = %q, want one links failure that says the link points outside the repo", got)
	}
}

// A failure is one line, whatever the link holds. %0A is a line break written
// as a code, and it must not split the line when the path is printed.
func TestLinksFailureIsOneLine(t *testing.T) {
	t.Parallel()
	got := linkFailures(t, map[string]string{"README.md": "[a](gone%0A::made-up)\n"}, "README.md")
	if len(got) != 1 || !strings.HasPrefix(got[0], "links: README.md:1: ") {
		t.Errorf("failures = %q, want exactly one line, starting with the links rule", got)
	}
}

// A link is resolved from the directory of the file that holds it.
func TestLinksResolveFromTheFile(t *testing.T) {
	t.Parallel()
	files := map[string]string{"docs/page.md": "[up](../README.md) [gone](other.md)\n", "README.md": "# x\n"}
	got := linkFailures(t, files, "docs/page.md")
	if len(got) != 1 || !strings.Contains(got[0], "docs/other.md") {
		t.Errorf("failures = %q, want one, for docs/other.md", got)
	}
}

// The list of top-level names is held here as well. Adding a name to the
// program means changing this test too, which makes the change high risk
// and easy to see in review.
func TestTopLevelListIsHeld(t *testing.T) {
	t.Parallel()
	want := []string{
		".claude", ".editorconfig", ".github", ".gitignore", "CHANGELOG.md",
		"CLAUDE.md", "CODEOWNERS", "CONTRIBUTING.md", "LICENSE", "Makefile",
		"README.md", "SECURITY.md", "cmd", "docs", "facto.yaml", "go.mod",
		"go.sum", "internal", "scripts", "templates", "testdata",
	}
	var got []string
	for name, allowed := range topLevel {
		if allowed {
			got = append(got, name)
		}
	}
	slices.Sort(got)
	if !slices.Equal(got, want) {
		t.Errorf("top-level names = %v, want %v", got, want)
	}
}
