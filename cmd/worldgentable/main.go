// Command worldgentable writes data/files/worldgen.json from a folder of the
// world generation tables (biome_ids.json, feature_rule_order.json) the BDS dump scripts write, one file per table named as
// worldgentable.Tables lists them. It checks that every table comes back from
// worldgen.json with the same values before it writes anything.
//
//	go run ./cmd/worldgentable -in <folder of dumped tables> -out data/files/worldgen.json
//	go run ./cmd/worldgentable -split <folder>
package main

import (
	"fmt"
	"os"

	"github.com/helix-bedrock/helix-data/internal/tablecmd"
	"github.com/helix-bedrock/helix-data/worldgentable"
)

func main() {
	f := tablecmd.File{
		Name:   "worldgentable",
		Tables: worldgentable.Tables,
		Build:  worldgentable.Build,
		Doc:    worldgentable.Doc,
	}
	if err := tablecmd.Run(f, os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "worldgentable:", err)
		os.Exit(1) //nolint:forbidigo // command exit status
	}
}
