// Command jigsawtable writes data/files/jigsaw.json from a folder of the
// jigsaw tables (villages.json, ancient_city.json, bastion.json, trial_chambers.json) the BDS dump scripts write, one file per table named as
// jigsawtable.Tables lists them. It checks that every table comes back from
// jigsaw.json with the same values before it writes anything.
//
//	go run ./cmd/jigsawtable -in <folder of dumped tables> -out data/files/jigsaw.json
//	go run ./cmd/jigsawtable -split <folder>
package main

import (
	"fmt"
	"os"

	"github.com/helix-bedrock/helix-data/internal/tablecmd"
	"github.com/helix-bedrock/helix-data/jigsawtable"
)

func main() {
	f := tablecmd.File{
		Name:   "jigsawtable",
		Tables: jigsawtable.Tables,
		Build:  jigsawtable.Build,
		Doc:    jigsawtable.Doc,
	}
	if err := tablecmd.Run(f, os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "jigsawtable:", err)
		os.Exit(1) //nolint:forbidigo // command exit status
	}
}
