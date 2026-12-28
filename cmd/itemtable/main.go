// Command itemtable writes data/files/items.json from a folder of the
// per-item tables the BDS dump tools write (items.json from
// "blockstates items", item_definitions.json from cmd/entities, and the
// tables dumped from BDS: mining.json, enchantments.json and the rest, one
// file per table named as itemtable.Tables lists them). It checks that
// every table comes back from items.json with the same values before it
// writes anything.
//
//	go run ./cmd/itemtable -in <folder of dumped tables> -out data/files/items.json
//	go run ./cmd/itemtable -split <folder>
package main

import (
	"fmt"
	"os"

	"github.com/helix-bedrock/helix-data/internal/tablecmd"
	"github.com/helix-bedrock/helix-data/itemtable"
)

func main() {
	f := tablecmd.File{
		Name:   "itemtable",
		Tables: itemtable.Tables,
		Build:  itemtable.Build,
		Doc: func(name string) ([]byte, error) {
			t, err := itemtable.Embedded()
			if err != nil {
				return nil, err
			}
			return t.Doc(name)
		},
	}
	if err := tablecmd.Run(f, os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "itemtable:", err)
		os.Exit(1) //nolint:forbidigo // command exit status
	}
}
