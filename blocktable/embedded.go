package blocktable

import (
	"fmt"
	"sync"

	files "github.com/helix-bedrock/helix-data/data/files"
)

// File is blocks.json's path in helix-data's embedded files.
const File = "blocks.json"

// embedded is the embedded blocks.json, loaded once on first use and read
// only after that.
var embedded = sync.OnceValues(func() (*Table, error) {
	raw, err := files.Files().ReadFile(File)
	if err != nil {
		return nil, fmt.Errorf("blocktable: read %s: %w", File, err)
	}
	return Load(raw)
})

// Embedded returns helix-data's own blocks.json, loaded on the first call.
// Any goroutine may call it.
func Embedded() (*Table, error) { return embedded() }

// Decode decodes the named table of the embedded blocks.json into v (see
// [Table.Decode]).
func Decode(name string, v any) error {
	t, err := Embedded()
	if err != nil {
		return err
	}
	return t.Decode(name, v)
}

// SupportRules returns each block's support rule (which of its faces hold
// what is attached to them: "all", "top", "bottom", "ends", "not_top" or a
// rule that reads the block's state), keyed by block name. A block not
// listed holds nothing. Each call returns a fresh copy.
func SupportRules() (map[string]string, error) {
	var doc struct {
		// Rules are the support rules by block name.
		Rules map[string]string `json:"rules"`
	}
	if err := Decode("support", &doc); err != nil {
		return nil, err
	}
	return doc.Rules, nil
}

// SolidBlocks returns the block types whose BDS Block solid flag is set
// (full opaque blocks such as stone, not glass, leaves, slabs or stairs),
// sorted. Each call returns a fresh copy.
func SolidBlocks() ([]string, error) {
	var doc struct {
		// Solid are the solid blocks.
		Solid []string `json:"solid"`
	}
	if err := Decode("block_solid", &doc); err != nil {
		return nil, err
	}
	return doc.Solid, nil
}

// TypeFlags is what BDS keeps on a block type (every state shares it) as
// flags.
type TypeFlags struct {
	// Properties is BDS's block property bit set: cube shaped 1<<18,
	// leaves 1<<5, prevents jumping 1<<30 and the rest.
	Properties uint64 `json:"properties"`
	// MaterialFlags is the flag byte of the block's material: bit 0 never
	// buildable, 1 liquid, 2 blocks motion, 3 blocks precipitation, 4
	// solid, 5 super hot.
	MaterialFlags uint8 `json:"material_flags"`
}

// AllTypeFlags returns each block type's flags, keyed by block name. Each
// call returns a fresh copy.
func AllTypeFlags() (map[string]TypeFlags, error) {
	var doc struct {
		// Blocks are the flags by block name.
		Blocks map[string]TypeFlags `json:"blocks"`
	}
	if err := Decode("block_type_flags", &doc); err != nil {
		return nil, err
	}
	return doc.Blocks, nil
}

// LiquidHolders returns the blocks that can hold a liquid in their second
// layer (waterlogging), sorted. Each call returns a fresh copy.
func LiquidHolders() ([]string, error) {
	var names []string
	if err := Decode("liquid_holders", &names); err != nil {
		return nil, err
	}
	return names, nil
}
