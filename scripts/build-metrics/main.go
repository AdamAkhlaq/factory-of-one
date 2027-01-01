// Command build-metrics collects the numbers about how this repo is built.
//
// It writes two files: docs/metrics/data.jsonl, with one line of JSON for
// each merged pull request, and docs/metrics.md, a page built from that data.
// Run it from the repo root:
//
//	go run ./scripts/build-metrics          read GitHub, write both files
//	go run ./scripts/build-metrics -render  rebuild the page from the data only
//
// The work has three parts, each in its own file. github.go asks GitHub.
// record.go turns a pull request and its run record into one line of data.
// page.go turns the lines into the page.
package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// Where the two files go, relative to the repo root.
const (
	dataFile = "docs/metrics/data.jsonl"
	pageFile = "docs/metrics.md"
)

func main() {
	render := flag.Bool("render", false, "rebuild the page from the data file, without GitHub")
	flag.Parse()
	if err := run(*render, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, "build-metrics:", err)
		os.Exit(1)
	}
}

// run does the whole job. Nothing is written until everything has been read,
// so a failure leaves both files as they were.
func run(renderOnly bool, warnings io.Writer) error {
	if renderOnly {
		data, err := os.ReadFile(dataFile)
		if err != nil {
			return err
		}
		lines, err := decode(data)
		if err != nil {
			return fmt.Errorf("%s: %w", dataFile, err)
		}
		return os.WriteFile(pageFile, []byte(page(lines)), 0o644)
	}

	lines, err := collect(warnings)
	if err != nil {
		return err
	}
	data, err := encode(lines)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(dataFile), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(dataFile, data, 0o644); err != nil {
		return err
	}
	return os.WriteFile(pageFile, []byte(page(lines)), 0o644)
}

// encode writes one JSON object on each line.
func encode(lines []line) ([]byte, error) {
	var out bytes.Buffer
	enc := json.NewEncoder(&out)
	// Without this, Go writes <, > and & in a title as codes such as \u003c.
	enc.SetEscapeHTML(false)
	for _, l := range lines {
		if err := enc.Encode(l); err != nil {
			return nil, err
		}
	}
	return out.Bytes(), nil
}

// decode is the opposite of encode.
func decode(data []byte) ([]line, error) {
	var lines []line
	dec := json.NewDecoder(bytes.NewReader(data))
	for {
		var l line
		// Decode reads one JSON value at a time and returns io.EOF at the end.
		err := dec.Decode(&l)
		if errors.Is(err, io.EOF) {
			return lines, nil
		}
		if err != nil {
			return nil, err
		}
		lines = append(lines, l)
	}
}
