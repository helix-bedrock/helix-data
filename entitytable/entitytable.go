// Package entitytable reads and writes helix-data's data/files/entities.json:
// every vanilla entity definition, entity loot table and spawn rule file BDS
// uses, from its vanilla behaviour packs layered as BDS layers them, in one
// file. Under "entities" each entity has its "definition" and, if it has
// one, its "spawn_rules", each the pack file as it is; under "loot_tables"
// each loot table an entity names, by the path entity definitions name it
// by (such as "loot_tables/entities/zombie.json").
// Each table keeps its name and dumped shape: [Table.Doc] and [Table.Decode]
// give a table back with the values it was dumped with (see
// internal/sectionfile for the format).
//
// The package uses only the standard library.
package entitytable

import (
	"fmt"
	"sync"

	files "github.com/helix-bedrock/helix-data/data/files"
	"github.com/helix-bedrock/helix-data/internal/sectionfile"
)

// File is entities.json's path in helix-data's embedded files.
const File = "entities.json"

// Table is entities.json loaded. It is read only once loaded, so any goroutine
// may call its methods at any time.
type Table struct {
	// t is the loaded file.
	t *sectionfile.Table
}

// Load reads entities.json.
func Load(raw []byte) (*Table, error) {
	t, err := sectionfile.Load(schema, raw)
	if err != nil {
		return nil, err
	}
	return &Table{t: t}, nil
}

// Build makes entities.json from the dumped tables, keyed by table name (the
// file name without ".json", see [Tables]). Every table must be there. It
// checks that [Table.Doc] gives every table back with the same values
// before it returns.
func Build(docs map[string][]byte) ([]byte, error) { return sectionfile.Build(schema, docs) }

// Tables returns the names of the tables entities.json holds, in order.
func Tables() []string { return schema.Tables() }

// Doc returns the named table's document as JSON, with the same keys and
// values as the file it was dumped to (the document's own keys come
// sorted; everything below them keeps its dumped key order and number
// text).
func (t *Table) Doc(name string) ([]byte, error) { return t.t.Doc(name) }

// Decode decodes the named table's document (see [Table.Doc]) into v, as
// encoding/json would decode the dumped file.
func (t *Table) Decode(name string, v any) error { return t.t.Decode(name, v) }

// embedded is the embedded entities.json, loaded once on first use and read
// only after that.
var embedded = sync.OnceValues(func() (*Table, error) {
	raw, err := files.Files().ReadFile(File)
	if err != nil {
		return nil, fmt.Errorf("entitytable: read %s: %w", File, err)
	}
	return Load(raw)
})

// Embedded returns helix-data's own entities.json, loaded on the first call. Any
// goroutine may call it.
func Embedded() (*Table, error) { return embedded() }

// Doc returns the named table of the embedded entities.json (see [Table.Doc]).
func Doc(name string) ([]byte, error) {
	t, err := Embedded()
	if err != nil {
		return nil, err
	}
	return t.Doc(name)
}

// Decode decodes the named table of the embedded entities.json into v (see
// [Table.Decode]).
func Decode(name string, v any) error {
	t, err := Embedded()
	if err != nil {
		return err
	}
	return t.Decode(name, v)
}

// Equal reports whether a dumped table's document and the one [Table.Doc]
// gives back hold the same values, numbers compared as their text.
func Equal(dumped, got []byte) (bool, error) { return sectionfile.Equal(dumped, got) }
