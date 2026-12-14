package itemtable

import "github.com/helix-bedrock/helix-data/internal/tablefile"

// Table is items.json loaded. It is read only once loaded, so any
// goroutine may call its methods at any time.
type Table struct {
	// t is the loaded file.
	t *tablefile.Table
}

// Load reads items.json.
func Load(raw []byte) (*Table, error) {
	t, err := tablefile.Load(schema, raw)
	if err != nil {
		return nil, err
	}
	return &Table{t: t}, nil
}

// Build makes items.json from the dumped tables, keyed by table name
// (the file name without ".json", see [Tables]). Every table must be
// there. It checks that [Table.Doc] gives every table back with the same
// values before it returns.
func Build(docs map[string][]byte) ([]byte, error) { return tablefile.Build(schema, docs) }

// Tables returns the names of the tables items.json holds, such as
// "items" or "mining".
func Tables() []string { return schema.Tables() }

// Names returns every entry name in the table (items, and the blocks the item
// tables name), sorted.
func (t *Table) Names() []string { return t.t.Names() }

// Doc returns the named table's document as JSON, with the same keys and
// values as the file it was dumped to (the order of keys in an object may
// differ; lists of names are sorted, as dumped, and the compost records
// come sorted by item).
func (t *Table) Doc(name string) ([]byte, error) { return t.t.Doc(name) }

// Decode decodes the named table's document (see [Table.Doc]) into v,
// as encoding/json would decode the dumped file.
func (t *Table) Decode(name string, v any) error { return t.t.Decode(name, v) }
