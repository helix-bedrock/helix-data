package data

import (
	_ "embed"
	"fmt"

	"github.com/helix-bedrock/protocol/nbt"
)

//go:embed files/bds/item_tags.nbt
var itemTags []byte

// ItemTags are the tags BDS gives items of their own, keyed by item name. The values were read out of
// a BDS world: every item put by `replaceitem` into chests (Made), and chests holding items with no tag
// loaded from a structure and saved again (Loaded). Items with durability are not listed: BDS gives
// each of them a Damage of 0, which follows from the durability table.
type ItemTags struct {
	// Version is the game version the tags were read from.
	Version string `nbt:"version"`
	// Made is the tag a newly made item holds, by item name: a rocket flies at Flight 1, a firework
	// star is a black small ball, a banner has the plain Type.
	Made map[string]map[string]any `nbt:"made"`
	// Loaded are the items that also get their Made tag when one with no tag is loaded. An old rocket
	// or star with no tag stays without one, so it does not stack with a new one.
	Loaded []string `nbt:"loaded"`
}

// ReadItemTags reads the tags BDS gives items of their own. Each call decodes a fresh copy.
func ReadItemTags() (*ItemTags, error) {
	t := &ItemTags{}
	if err := nbt.UnmarshalEncoding(itemTags, t, nbt.LittleEndian); err != nil {
		return nil, fmt.Errorf("data: item tags: %w", err)
	}
	return t, nil
}
