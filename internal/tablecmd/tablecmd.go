// Package tablecmd is the command line cmd/blocktable, cmd/itemtable,
// cmd/jigsawtable and cmd/worldgentable share: merge a folder of dumped
// tables into one file, or split the embedded file back into its tables.
package tablecmd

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

// File is one merged table file's operations.
type File struct {
	// Name is the command's name, such as "blocktable".
	Name string
	// Tables returns the names of the tables the file holds.
	Tables func() []string
	// Build merges the dumped tables, keyed by name, into the file,
	// refusing unless every table comes back with the same values.
	Build func(docs map[string][]byte) ([]byte, error)
	// Doc returns the named table of the embedded file as JSON.
	Doc func(name string) ([]byte, error)
}

// Run reads every table from -in and writes the merged file to -out, or
// with -split writes every table of the embedded file to a folder. It
// reports what it did to out.
func Run(f File, args []string, out io.Writer) error {
	fs := flag.NewFlagSet(f.Name, flag.ContinueOnError)
	in := fs.String("in", "", "folder holding the dumped tables, one <table>.json each (required)")
	dst := fs.String("out", "", "merged file to write (required with -in)")
	split := fs.String("split", "", "folder to write every table of the embedded file to")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *split != "" {
		return splitTables(f, *split, out)
	}
	if *in == "" || *dst == "" {
		return errors.New("needs -in and -out, or -split")
	}
	docs := map[string][]byte{}
	total := 0
	for _, name := range f.Tables() {
		raw, err := os.ReadFile(filepath.Join(*in, name+".json")) //nolint:gosec // a folder the person running it named
		if err != nil {
			return fmt.Errorf("read table: %w", err)
		}
		docs[name] = raw
		total += len(raw)
	}
	b, err := f.Build(docs)
	if err != nil {
		return err
	}
	if err := os.WriteFile(*dst, b, 0o600); err != nil {
		return fmt.Errorf("write: %w", err)
	}
	_, err = fmt.Fprintf(out, "%d tables, %d bytes in, %d bytes out\n", len(docs), total, len(b))
	return err
}

// splitTables writes every table of the embedded file to dir, one
// indented file per table.
func splitTables(f File, dir string, out io.Writer) error {
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return fmt.Errorf("make folder: %w", err)
	}
	for _, name := range f.Tables() {
		raw, err := f.Doc(name)
		if err != nil {
			return err
		}
		var buf bytes.Buffer
		if err := json.Indent(&buf, raw, "", " "); err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		buf.WriteByte('\n')
		if err := os.WriteFile(filepath.Join(dir, name+".json"), buf.Bytes(), 0o600); err != nil {
			return fmt.Errorf("write table: %w", err)
		}
	}
	_, err := fmt.Fprintf(out, "%d tables written to %s\n", len(f.Tables()), dir)
	return err
}
