package data

import (
	"fmt"

	"github.com/helix-bedrock/helix-data/blocktable"
	"github.com/helix-bedrock/helix-data/identifier"
)

// BlockLangKeys gives the key of the text clients name a block by in their own language, such as
// "tile.log.oak.name" for minecraft:oak_log.
type BlockLangKeys struct {
	// listed are the keys that do not follow the block's name, most of them from the time several
	// blocks shared one, by block name.
	listed map[string]string
}

// LangKeys returns the text keys of every block. Each call decodes a fresh copy.
func LangKeys() (BlockLangKeys, error) {
	var doc struct {
		Keys map[string]string `json:"keys"`
	}
	if err := blocktable.Decode("lang_keys", &doc); err != nil {
		return BlockLangKeys{}, fmt.Errorf("data: lang keys: %w", err)
	}
	return BlockLangKeys{listed: doc.Keys}, nil
}

// Of is the key of the named block's text, the one that follows from its name for a block that is
// not listed.
func (k BlockLangKeys) Of(block string) string {
	if key, ok := k.listed[block]; ok {
		return key
	}
	return "tile." + identifier.Short(block) + ".name"
}
