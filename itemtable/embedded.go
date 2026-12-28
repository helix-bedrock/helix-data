package itemtable

import (
	"fmt"
	"sync"

	files "github.com/helix-bedrock/helix-data/data/files"
)

// File is items.json's path in helix-data's embedded files.
const File = "items.json"

// embedded is the embedded items.json, loaded once on first use and read
// only after that.
var embedded = sync.OnceValues(func() (*Table, error) {
	raw, err := files.Files().ReadFile(File)
	if err != nil {
		return nil, fmt.Errorf("itemtable: read %s: %w", File, err)
	}
	return Load(raw)
})

// Embedded returns helix-data's own items.json, loaded on the first call.
// Any goroutine may call it.
func Embedded() (*Table, error) { return embedded() }

// Decode decodes the named table of the embedded items.json into v (see
// [Table.Decode]).
func Decode(name string, v any) error {
	t, err := Embedded()
	if err != nil {
		return err
	}
	return t.Decode(name, v)
}

// Equal reports whether a dumped table's document and the one
// [Table.Doc] gives back hold the same values, numbers compared as their
// text (the compost records compared sorted by item).
func Equal(name string, dumped, got []byte) (bool, error) { return schema.Equal(name, dumped, got) }
