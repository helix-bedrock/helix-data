// Command poiblocks writes data/files/bds/poi_blocks.json from a BDS install: the types of
// points of interest the world keeps by position, from the poi folder of the vanilla behaviour
// packs, layered the way BDS layers them.
//
//	go run ./cmd/poiblocks -bds <bds folder> -version 1.26.70 -out data/files/bds
package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"

	"github.com/helix-bedrock/helix-data/brarchive"
	"github.com/helix-bedrock/helix-data/commandenum"
	"github.com/helix-bedrock/helix-data/data"
	"github.com/helix-bedrock/helix-data/mcb"
	"github.com/helix-bedrock/helix-data/pack"
)

// note is the file's own explanation.
const note = "The types of points of interest the world keeps by position (the poi.<dimension>.regions keys and /locate poi), in the order of the ids a new world gives them. tickets is how many mobs one can take in at once, range how near counts as there, tags the groups a type is in, those a group takes in from another included. Villages claim theirs by poi_types.json."

func main() {
	bds := flag.String("bds", "", "BDS folder")
	version := flag.String("version", "", "BDS version")
	out := flag.String("out", "", "output folder")
	flag.Parse()
	if *bds == "" || *version == "" || *out == "" {
		flag.Usage()
		os.Exit(2) //nolint:forbidigo // a command reports failure through its exit status
	}
	if err := run(*bds, *version, *out); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1) //nolint:forbidigo // a command reports failure through its exit status
	}
}

// run reads the packs of the BDS install at bds and writes the file to out.
func run(bds, version, out string) error {
	packs, err := pack.Vanilla(filepath.Join(bds, "behavior_packs"))
	if err != nil {
		return err
	}
	types, groups := map[string]data.POIBlock{}, map[string][]string{}
	for _, p := range packs {
		if err := each(p, "blocks", func(b []byte) error {
			t, err := mcb.DecodePOIBlock(b)
			types[t.Identifier] = data.POIBlock{Name: t.Identifier, Tickets: t.Tickets, Range: t.Range, Blocks: t.Blocks, Tags: t.Tags}
			return err
		}); err != nil {
			return err
		}
		if err := each(p, "tags", func(b []byte) error {
			t, err := mcb.DecodePOITag(b)
			groups[t.Identifier] = t.Tags
			return err
		}); err != nil {
			return err
		}
	}
	// The order of the ids is that of the list BDS sends with /locate poi.
	order, err := data.CommandEnum(commandenum.PoiType).Values()
	if err != nil {
		return err
	}
	if len(order) != len(types) {
		return fmt.Errorf("%d types in the packs, %d in the command list", len(types), len(order))
	}
	doc := data.POIBlockFile{Note: note, Version: version}
	for _, name := range order {
		t, ok := types[name]
		if !ok {
			return fmt.Errorf("the packs have no %s", name)
		}
		t.Tags = withParents(t.Tags, groups)
		doc.Types = append(doc.Types, t)
	}
	var b bytes.Buffer
	e := json.NewEncoder(&b)
	e.SetEscapeHTML(false)
	e.SetIndent("", " ")
	if err := e.Encode(doc); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(out, "poi_blocks.json"), b.Bytes(), 0o644) //nolint:gosec // generated data files are committed and must be readable
}

// each runs fn on every definition in one archive of the pack's poi folder; a pack without it
// has none.
func each(dir, archive string, fn func(b []byte) error) error {
	b, err := os.ReadFile(filepath.Join(dir, "__brarchive", "poi", archive+".brarchive")) //nolint:gosec // the path is one the person passed on the command line
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	} else if err != nil {
		return err
	}
	files, err := brarchive.Read(b)
	if err != nil {
		return fmt.Errorf("%s: %w", dir, err)
	}
	for _, f := range files {
		if err := fn(f.Data); err != nil {
			return fmt.Errorf("%s: %s: %w", dir, f.Name, err)
		}
	}
	return nil
}

// withParents is tags and every group that holds one of them, sorted.
func withParents(tags []string, groups map[string][]string) []string {
	out := slices.Clone(tags)
	for i := 0; i < len(out); i++ {
		for parent, held := range groups {
			if slices.Contains(held, out[i]) && !slices.Contains(out, parent) {
				out = append(out, parent)
			}
		}
	}
	slices.Sort(out)
	return out
}
