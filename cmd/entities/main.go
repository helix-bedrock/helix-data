// Command entities writes data/files/entities.json from a BDS install, and
// item_definitions.json to the folder of dumped item tables that cmd/itemtable
// merges into items.json: every vanilla entity definition, entity loot table
// (entity and gameplay loot), spawn rule and data-driven item definition, with
// the vanilla behaviour packs layered the way BDS layers them. entities.json is
// written through entitytable.Build, which refuses unless every table comes
// back with the same values.
//
//	go run ./cmd/entities -bds <bds folder> -out data/files -tables <dumped item tables folder>
package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/helix-bedrock/helix-data/brarchive"
	"github.com/helix-bedrock/helix-data/entitytable"
	"github.com/helix-bedrock/helix-data/mcb"
	"github.com/helix-bedrock/helix-data/pack"
)

func main() {
	bds := flag.String("bds", "", "BDS folder")
	out := flag.String("out", "", "output folder")
	tables := flag.String("tables", "", "folder of dumped item tables to write item_definitions.json to")
	flag.Parse()
	if *bds == "" || *out == "" || *tables == "" {
		flag.Usage()
		os.Exit(2) //nolint:forbidigo // a command reports failure through its exit status
	}
	if err := run(*bds, *out, *tables); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1) //nolint:forbidigo // a command reports failure through its exit status
	}
}

// run stacks the vanilla behaviour packs of the BDS install at bds and writes
// entities.json to out and item_definitions.json to tables.
func run(bds, out, tables string) error {
	packs, err := pack.Vanilla(filepath.Join(bds, "behavior_packs"))
	if err != nil {
		return err
	}
	entities, loot, spawns := map[string]json.RawMessage{}, map[string]json.RawMessage{}, map[string]json.RawMessage{}
	items := map[string]json.RawMessage{}
	for _, p := range packs {
		if err := readArchive(p, "items.brarchive", "minecraft:item", items); err != nil {
			return err
		}
		if err := readArchive(p, "entities.brarchive", "minecraft:entity", entities); err != nil {
			return err
		}
		if err := readArchive(p, "spawn_rules.brarchive", "minecraft:spawn_rules", spawns); err != nil {
			return err
		}
		if err := readLoot(p, loot); err != nil {
			return err
		}
	}
	docs := map[string][]byte{}
	for name, m := range map[string]map[string]json.RawMessage{
		entitytable.TableEntities: entities, entitytable.TableLoot: loot, entitytable.TableSpawnRules: spawns,
	} {
		var b bytes.Buffer
		e := json.NewEncoder(&b)
		e.SetEscapeHTML(false) // keep the pack files' text as it is
		if err := e.Encode(m); err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		docs[name] = b.Bytes()
	}
	merged, err := entitytable.Build(docs)
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(out, entitytable.File), merged, 0o644); err != nil { //nolint:gosec // generated data files are committed and must be readable
		return fmt.Errorf("write %s: %w", entitytable.File, err)
	}
	if err := os.MkdirAll(tables, 0o750); err != nil {
		return fmt.Errorf("make tables folder: %w", err)
	}
	if err := write(filepath.Join(tables, "item_definitions.json"), items); err != nil {
		return err
	}
	fmt.Printf("%d entities, %d loot tables, %d spawn rules, %d items from %d packs\n", len(entities), len(loot), len(spawns), len(items), len(packs))
	return nil
}

// readArchive reads the JSON files of one archive, keyed by the identifier
// in their description under root, such as "minecraft:entity".
func readArchive(pack, archive, root string, into map[string]json.RawMessage) error {
	b, err := os.ReadFile(filepath.Join(pack, "__brarchive", archive)) //nolint:gosec // the path is one the person passed on the command line
	if os.IsNotExist(err) {
		return nil
	} else if err != nil {
		return err
	}
	files, err := brarchive.Read(b)
	if err != nil {
		return fmt.Errorf("%s: %w", pack, err)
	}
	for _, f := range files {
		data := f.Data
		if bytes.HasPrefix(data, mcb.Magic) {
			// Some item definitions are in BDS's binary form, not JSON.
			raw, err := mcb.Decode(data)
			if err != nil {
				return fmt.Errorf("%s: %s: %w", pack, f.Name, err)
			}
			data = raw
		}
		var doc map[string]json.RawMessage
		if err := json.Unmarshal(data, &doc); err != nil {
			return fmt.Errorf("%s: %s: %w", pack, f.Name, err)
		}
		var body struct {
			Description struct {
				Identifier string `json:"identifier"`
			} `json:"description"`
		}
		if raw, ok := doc[root]; ok {
			if err := json.Unmarshal(raw, &body); err != nil {
				return fmt.Errorf("%s: %s: %w", pack, f.Name, err)
			}
		}
		id := body.Description.Identifier
		if id == "" {
			// vanilla_1.16.100 has an npc.json with only a component and no
			// identifier, so it cannot apply to any entity.
			continue
		}
		into[id] = json.RawMessage(bytes.Clone(data))
	}
	return nil
}

// lootDirs are the loot table folders an entity names: its death drops and equipment
// (entities), and what a fishing hook catches (gameplay, through its minecraft:loot).
var lootDirs = []string{"entities", "gameplay"}

// readLoot reads the tables of lootDirs, keyed by the path entity definitions use, such
// as "loot_tables/entities/zombie.json".
func readLoot(pack string, into map[string]json.RawMessage) error {
	for _, sub := range lootDirs {
		if err := readLootDir(pack, filepath.Join(pack, "loot_tables", sub), into); err != nil {
			return err
		}
	}
	return nil
}

// readLootDir reads one folder of readLoot.
func readLootDir(pack, dir string, into map[string]json.RawMessage) error {
	if _, err := os.Stat(dir); os.IsNotExist(err) {
		return nil
	}
	return filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".json") {
			return err
		}
		b, err := os.ReadFile(path) //nolint:gosec // the path is one the person passed on the command line
		if err != nil {
			return err
		}
		if !json.Valid(b) {
			return fmt.Errorf("%s: invalid JSON", path)
		}
		rel, err := filepath.Rel(pack, path)
		if err != nil {
			return err
		}
		into[filepath.ToSlash(rel)] = json.RawMessage(b)
		return nil
	})
}

// write writes m as compact JSON, one key per line, sorted, so diffs
// between versions stay readable.
func write(path string, m map[string]json.RawMessage) error {
	keys := slices.Sorted(maps.Keys(m))
	var buf bytes.Buffer
	buf.WriteString("{\n")
	for i, k := range keys {
		var c bytes.Buffer
		if err := json.Compact(&c, m[k]); err != nil {
			return fmt.Errorf("%s: %w", k, err)
		}
		kb, err := json.Marshal(k)
		if err != nil {
			return err
		}
		buf.Write(kb)
		buf.WriteByte(':')
		buf.Write(c.Bytes())
		if i < len(keys)-1 {
			buf.WriteByte(',')
		}
		buf.WriteByte('\n')
	}
	buf.WriteString("}\n")
	return os.WriteFile(path, buf.Bytes(), 0o644) //nolint:gosec // generated data files are committed and must be readable
}
