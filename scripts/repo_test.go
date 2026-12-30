// Acceptance tests for issue #1 that read files at the repo root: the module
// line and Go version the issue promises, criterion 7 (how tests are written)
// and criterion 8 (licence and README).
package scripts_test

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// readRootFile returns a file at the repo root with every run of spaces and
// line breaks squeezed to one space, so line wrapping cannot hide a phrase.
func readRootFile(t *testing.T, name string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(repoRoot(t), name))
	if err != nil {
		t.Fatal(err)
	}
	return strings.Join(strings.Fields(string(data)), " ")
}

// Interfaces in the issue: the module path and the Go directive.
func TestGoMod(t *testing.T) {
	t.Parallel()
	data, err := os.ReadFile(filepath.Join(repoRoot(t), "go.mod"))
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(string(data), "\n")
	for _, want := range []string{"module github.com/AdamAkhlaq/factory-of-one", "go 1.26"} {
		if !slices.Contains(lines, want) {
			t.Errorf("go.mod has no line %q", want)
		}
	}
}

// Criterion 8: LICENSE is MIT, copyright 2026 Adam Akhlaq.
func TestLicence(t *testing.T) {
	t.Parallel()
	text := readRootFile(t, "LICENSE")
	if !regexp.MustCompile(`Copyright (\(c\) |© )?2026 Adam Akhlaq`).MatchString(text) {
		t.Errorf("LICENSE does not say: Copyright (c) 2026 Adam Akhlaq")
	}
	// The name, the grant and the warranty notice of the standard MIT text.
	for _, phrase := range []string{
		"MIT License",
		"Permission is hereby granted, free of charge, to any person obtaining a copy",
		`THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND`,
	} {
		if !strings.Contains(text, phrase) {
			t.Errorf("LICENSE is missing the MIT phrase %q", phrase)
		}
	}
}

// Criterion 8: the README says how to try it. A test can only check that the
// one command that exists is named. Whether the README says what this is and
// what state it is in is for a reviewer to judge.
//
// The amendment adds that the README mentions the docs-only fast path and
// CHECK_BASE. The wording is not fixed, so "docs-only" or "fast path", in
// any case and with a space or a hyphen, counts as a mention.
func TestReadme(t *testing.T) {
	t.Parallel()
	text := readRootFile(t, "README.md")
	if !strings.Contains(text, "facto version") {
		t.Errorf("README.md does not show how to run `facto version`")
	}
	if !regexp.MustCompile(`(?i)docs[- ]only|fast[- ]path`).MatchString(text) {
		t.Errorf("README.md does not mention the docs-only fast path")
	}
	if !strings.Contains(text, "CHECK_BASE") {
		t.Errorf("README.md does not mention CHECK_BASE")
	}
}

// Criterion 7: tests use no sleeps and no real clock, and run in parallel.
//
// This test reads every _test.go file in the repo as text. A top-level test
// must call t.Parallel() as its first statement, and no test file may call a
// function in package time that waits or reads the clock. It cannot prove
// that a test stays off the network.
func TestTestsAreHermetic(t *testing.T) {
	t.Parallel()
	root := repoRoot(t)
	// (?m) lets ^ match at the start of every line. The part in the second
	// pair of brackets is empty when t.Parallel() is not the first statement.
	testFunc := regexp.MustCompile(`(?m)^func (Test\w*)\(t \*testing\.T\) \{\n(\tt\.Parallel\(\))?`)
	clock := regexp.MustCompile(`\btime\.(Sleep|Now|Since|Until|After|AfterFunc|Tick|NewTimer|NewTicker)\b`)

	// WalkDir calls the function once for every file and directory below root.
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			// Skip hidden directories such as .git, and fixture code.
			if path != root && (strings.HasPrefix(d.Name(), ".") || d.Name() == "testdata") {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, "_test.go") {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(root, path)
		for _, m := range testFunc.FindAllStringSubmatch(string(data), -1) {
			if m[2] == "" {
				t.Errorf("%s: %s does not start with t.Parallel()", rel, m[1])
			}
		}
		for _, call := range clock.FindAllString(string(data), -1) {
			t.Errorf("%s: uses %s, want no sleeps and no real clock", rel, call)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
