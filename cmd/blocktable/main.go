// Command blocktable writes data/files/blocks.json from a folder of the
// per-block tables the BDS dump scripts write (block_properties.json,
// support.json, block_defaults.json and the rest, one file per table named
// as blocktable.Tables lists them). It checks that every table comes back
// from blocks.json with the same values before it writes anything.
//
//	go run ./cmd/blocktable -in <folder of dumped tables> -out data/files/blocks.json
//	go run ./cmd/blocktable -split <folder>
package main

import (
	"fmt"
	"os"

	"github.com/helix-bedrock/helix-data/blocktable"
	"github.com/helix-bedrock/helix-data/internal/tablecmd"
)

func main() {
	f := tablecmd.File{
		Name:   "blocktable",
		Tables: blocktable.Tables,
		Build:  blocktable.Build,
		Doc: func(name string) ([]byte, error) {
			t, err := blocktable.Embedded()
			if err != nil {
				return nil, err
			}
			return t.Doc(name)
		},
	}
	if err := tablecmd.Run(f, os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "blocktable:", err)
		os.Exit(1) //nolint:forbidigo // command exit status
	}
}
