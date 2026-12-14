// Command blocktable writes data/files/blocks.json from a folder of the
// per-block tables the BDS dump scripts write (block_properties.json,
// support.json, block_defaults.json and the rest, one file per table named
// as blocktable.Tables lists them). It checks that every table comes back
// from blocks.json with the same values before it writes anything.
//
//	go run ./cmd/blocktable -in <folder of dumped tables> -out data/files/blocks.json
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

	"github.com/helix-bedrock/helix-data/blocktable"
)

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "blocktable:", err)
		os.Exit(1) //nolint:forbidigo // command exit status
	}
}

// run reads every table from -in and writes blocks.json to -out.
func run(args []string, out io.Writer) error {
	fs := flag.NewFlagSet("blocktable", flag.ContinueOnError)
	in := fs.String("in", "", "folder holding the dumped per-block tables (required)")
	dst := fs.String("out", "", "blocks.json to write (required with -in)")
	split := fs.String("split", "", "folder to write every table of the embedded blocks.json to")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *split != "" {
		return splitTables(*split, out)
	}
	if *in == "" || *dst == "" {
		return errors.New("needs -in and -out, or -split")
	}
	docs := map[string][]byte{}
	total := 0
	for _, name := range blocktable.Tables() {
		raw, err := os.ReadFile(filepath.Join(*in, name+".json")) //nolint:gosec // a folder the person running it named
		if err != nil {
			return fmt.Errorf("read table: %w", err)
		}
		docs[name] = raw
		total += len(raw)
	}
	b, err := blocktable.Build(docs)
	if err != nil {
		return err
	}
	if err := os.WriteFile(*dst, b, 0o600); err != nil {
		return fmt.Errorf("write: %w", err)
	}
	_, err = fmt.Fprintf(out, "%d tables, %d bytes in, %d bytes out\n", len(docs), total, len(b))
	return err
}

// splitTables writes every table of the embedded blocks.json to dir, one
// indented file per table.
func splitTables(dir string, out io.Writer) error {
	t, err := blocktable.Embedded()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return fmt.Errorf("make folder: %w", err)
	}
	for _, name := range blocktable.Tables() {
		raw, err := t.Doc(name)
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
	_, err = fmt.Fprintf(out, "%d tables written to %s\n", len(blocktable.Tables()), dir)
	return err
}
