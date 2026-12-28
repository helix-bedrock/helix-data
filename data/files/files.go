// Package files embeds the vanilla behaviour pack files and BDS tables of
// Minecraft 1.26.60 (BDS 1.26.60.6). It uses only the standard library, so
// programs that need just these files, such as the world generator, do not
// pull in the rest of helix-data's dependencies.
//
// This file is the only hand-written one in the folder; cmd/vanilla
// regenerates vanilla/ and leaves it alone.
package files

import (
	"embed"
	"io/fs"
)

//go:embed vanilla experiments bds blocks.json items.json entities.json jigsaw.json worldgen.json
var tree embed.FS

// FS is the read-only file tree: "vanilla/..." holds the vanilla behaviour
// pack folders (biomes, features, feature_rules, loot_tables, recipes,
// spawn_groups, structures, trading, worldgen) as BDS stacks them,
// "experiments/<name>/..." the same folders of each experimental pack on
// its own (such as "y_2026_drop_4"; a world with the experiment on reads
// them over vanilla/), "bds/..." the command list, the join packets, the goal order
// read out of BDS, and one file per group of tables extracted from BDS:
// blocks.json every per-block table (read it through the blocktable
// package), items.json every per-item table (itemtable), entities.json
// every entity definition, entity loot table and spawn rules file
// (entitytable), jigsaw.json the jigsaw tables of villages, ancient cities,
// bastions and trial chambers (jigsawtable), and worldgen.json the biome IDs
// and feature rule order (worldgentable).
// Files whose name starts with "_" or "." (such as _provenance.tsv) are not
// embedded.
type FS struct{}

// Files returns the file tree.
func Files() FS { return FS{} }

// Open implements fs.FS.
func (FS) Open(name string) (fs.File, error) { return tree.Open(name) }

// ReadFile implements fs.ReadFileFS. The bytes are a fresh copy.
func (FS) ReadFile(name string) ([]byte, error) { return tree.ReadFile(name) }

// ReadDir implements fs.ReadDirFS.
func (FS) ReadDir(name string) ([]fs.DirEntry, error) { return tree.ReadDir(name) }
