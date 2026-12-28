package data

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"fmt"

	"github.com/helix-bedrock/helix-data/blocktable"
	"github.com/helix-bedrock/helix-data/itemtable"
)

// BlockProperties holds the numbers BDS keeps for every state of one block.
type BlockProperties struct {
	// LightEmission is the light level the block gives off, 0 to 15.
	LightEmission Values[uint8] `json:"light_emission"`
	// LightDampening is how much light the block takes away, 0 to 15.
	LightDampening Values[uint8] `json:"light_dampening"`
	// FlameOdds is how readily fire spreads onto the block.
	FlameOdds Values[uint16] `json:"flame_odds"`
	// BurnOdds is how readily fire destroys the block.
	BurnOdds Values[uint16] `json:"burn_odds"`
	// ExplosionResistance is the block's resistance to explosions.
	ExplosionResistance Values[float32] `json:"explosion_resistance"`
	// Friction is the block's friction; higher is more slippery.
	Friction Values[float32] `json:"friction"`
	// DestroyTime is the block's hardness; -1 means unbreakable.
	DestroyTime Values[float32] `json:"destroy_time"`
	// LavaFlammable is set when lava lights fire next to the block. It is its own flag, not
	// FlameOdds: lava does not light flowers, which burn, and lights crimson planks, which
	// do not.
	LavaFlammable Values[uint8] `json:"lava_flammable"`
}

// Values is one property of a block: a single value shared by every state,
// or one value per state in the order of the block's states in
// [BlockStates].
type Values[T any] []T

// At returns the value of the block's i-th state, in [BlockStates] order.
// It returns the zero value if i is out of range.
func (v Values[T]) At(i int) T {
	if len(v) == 1 {
		return v[0]
	}
	if i >= 0 && i < len(v) {
		return v[i]
	}
	var zero T
	return zero
}

// UnmarshalJSON reads a single value or an array of values.
func (v *Values[T]) UnmarshalJSON(b []byte) error {
	if b = bytes.TrimSpace(b); len(b) > 0 && b[0] == '[' {
		var list []T
		if err := json.Unmarshal(b, &list); err != nil {
			return err
		}
		*v = list
		return nil
	}
	var one T
	if err := json.Unmarshal(b, &one); err != nil {
		return err
	}
	*v = Values[T]{one}
	return nil
}

// AllBlockProperties returns the properties of every block of [Version],
// keyed by block name, as BDS holds them at runtime. Each call decodes a
// fresh copy.
func AllBlockProperties() (map[string]BlockProperties, error) {
	var doc struct {
		Blocks map[string]BlockProperties `json:"blocks"`
	}
	if err := blocktable.Decode("block_properties", &doc); err != nil {
		return nil, fmt.Errorf("data: block properties: %w", err)
	}
	return doc.Blocks, nil
}

// BlockDefaults returns each block's default state of [Version]: block
// name to property values. JSON has one number type, so numbers (including
// the bytes boolean properties use) are float64. Each call decodes a fresh
// copy.
func BlockDefaults() (map[string]map[string]any, error) {
	var m map[string]map[string]any
	if err := blocktable.Decode("block_defaults", &m); err != nil {
		return nil, fmt.Errorf("data: block defaults: %w", err)
	}
	return m, nil
}

// ItemFlags are flags BDS keeps per item.
type ItemFlags struct {
	// FireResistant are the items whose dropped item fire and lava do not hurt.
	FireResistant []string `json:"fire_resistant"`
	// HandEquipped are the items held like a tool or weapon: swords, tools, spears, the mace,
	// shield and crossbow, rods, sticks and bones. A bow and a trident are not among them.
	HandEquipped []string `json:"hand_equipped"`
}

// AllItemFlags returns the flags BDS keeps per item of [Version]. Each call decodes a fresh
// copy.
func AllItemFlags() (ItemFlags, error) {
	var f ItemFlags
	if err := itemtable.Decode("item_flags", &f); err != nil {
		return ItemFlags{}, fmt.Errorf("data: item flags: %w", err)
	}
	return f, nil
}

// BlockTranslucency returns each block's translucency of [Version], 0 (opaque) to 1, keyed by
// block name, as BDS keeps it on the block type (every state shares it). World generation reads
// it. Each call decodes a fresh copy.
func BlockTranslucency() (map[string]float32, error) {
	var doc struct {
		Translucency map[string]float32 `json:"translucency"`
	}
	if err := blocktable.Decode("block_types", &doc); err != nil {
		return nil, fmt.Errorf("data: block types: %w", err)
	}
	return doc.Translucency, nil
}

// BlockTypeFlags is what BDS keeps on a block type (every state shares it) as flags.
type BlockTypeFlags struct {
	// Properties is BDS's BlockProperty bit set: CubeShaped 1<<18, Leaves 1<<5,
	// PreventsJumping 1<<30 and the rest (the BlockProperty* constants).
	Properties uint64 `json:"properties"`
	// MaterialFlags is the flag byte of the block's Material (the Material* constants).
	MaterialFlags uint8 `json:"material_flags"`
}

// BlockProperty bits of [BlockTypeFlags.Properties] that Helix reads, BDS's numbering.
const (
	// BlockPropertyHalfSlab marks single slabs; the double ones, full blocks, do not have it.
	BlockPropertyHalfSlab = 1 << 1
	// BlockPropertyFenceGate marks fence gates.
	BlockPropertyFenceGate = 1 << 4
	// BlockPropertyLeaves marks leaves.
	BlockPropertyLeaves = 1 << 5
	// BlockPropertyDoor marks doors, not trapdoors.
	BlockPropertyDoor = 1 << 9
	// BlockPropertySolidTop marks blocks that are solid seen from above: hopper, dirt path, farmland...
	BlockPropertySolidTop = 1 << 17
	// BlockPropertyCubeShaped marks blocks shaped as a full cube.
	BlockPropertyCubeShaped = 1 << 18
	// BlockPropertyPreventsJumping marks blocks a mob cannot jump from.
	BlockPropertyPreventsJumping = 1 << 30
)

// Material flag bits of [BlockTypeFlags.MaterialFlags], BDS's order.
const (
	// MaterialNeverBuildable marks materials nothing may be built on.
	MaterialNeverBuildable = 1 << 0
	// MaterialLiquid marks water and lava.
	MaterialLiquid = 1 << 1
	// MaterialBlocksMotion marks materials mobs cannot move through.
	MaterialBlocksMotion = 1 << 2
	// MaterialBlocksPrecipitation marks materials rain and snow stop at.
	MaterialBlocksPrecipitation = 1 << 3
	// MaterialSolid is the material's solid flag.
	MaterialSolid = 1 << 4
	// MaterialSuperHot marks materials that set things alight.
	MaterialSuperHot = 1 << 5
)

// AllBlockTypeFlags returns each block type's flags of [Version], keyed by block name. Each
// call decodes a fresh copy.
func AllBlockTypeFlags() (map[string]BlockTypeFlags, error) {
	var doc struct {
		Blocks map[string]BlockTypeFlags `json:"blocks"`
	}
	if err := blocktable.Decode("block_type_flags", &doc); err != nil {
		return nil, fmt.Errorf("data: block type flags: %w", err)
	}
	return doc.Blocks, nil
}

// BlockPathRules returns the rule each block type of [Version] uses to tell a mob's
// pathfinder whether it may move through the block, keyed by block name: "always",
// "never", "liquid", "door", "trapdoor", "slab", "top_snow", "lantern", "bed",
// "campfire", "fire", "scaffolding", "sweet_berry_bush", "big_dripleaf",
// "hanging_sign" or "pitcher_crop". Blocks not listed use BDS's default: pathable when
// the material does not block motion. Each call decodes a fresh copy.
func BlockPathRules() (map[string]string, error) {
	var doc struct {
		Rules map[string]string `json:"rules"`
	}
	if err := blocktable.Decode("block_path_rules", &doc); err != nil {
		return nil, fmt.Errorf("data: block path rules: %w", err)
	}
	return doc.Rules, nil
}
