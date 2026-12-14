// Package blocktable reads and writes blocks.json, the one file in which
// helix-data keeps every per-block table read out of BDS (materials,
// properties, drops, collision, support, connections and the rest).
//
// Each table BDS was dumped into keeps its own name ("support",
// "block_properties"...) and its own JSON shape: [Table.Doc] rebuilds a
// table's document exactly as the dump tools wrote it, and [Table.Decode]
// decodes it. blocks.json itself stores the tables per block instead of
// per table, the way BDS holds the values: a "defaults" value for each
// field, shared "profiles" of the block property fields, and per block
// only the fields that differ, with per-state values under "states" only
// where a block's states differ. [Build] makes blocks.json from the
// dumped tables and checks that every table comes back unchanged.
//
// The package uses only the standard library, so the world generator can
// read it without the rest of helix-data's dependencies.
package blocktable

// partKind is how one part of a table's document maps onto block fields.
type partKind uint8

const (
	// partMap is an object keyed by block name whose value is one field.
	partMap partKind = iota
	// partSplit is an object keyed by block name whose value is an object;
	// each of its keys is a field of its own (subs).
	partSplit
	// partList is a list of block names; each listed block has the field
	// set to true.
	partList
	// partEnum is one list of block names under each of keys; a listed
	// block has the field set to the key it is listed under.
	partEnum
	// partEnumMap is an object of block name lists keyed by value; a listed
	// block has the field set to that key.
	partEnumMap
)

// stateRule says where a split part's value goes in a block's entry.
type stateRule uint8

const (
	// stateNever keeps the value among the block's fields.
	stateNever stateRule = iota
	// stateAlways puts the value under the block's "states": it is a list
	// of per-state values.
	stateAlways
	// stateIfArray puts the value under "states" when it is an array (one
	// value per state in block_states.nbt order), else among the fields.
	stateIfArray
)

// sub is one key of a split part's per-block object.
type sub struct {
	// key is the key in the table's per-block object.
	key string
	// field is the field name in blocks.json.
	field string
	// states says whether the value goes under "states".
	states stateRule
}

// part is one key of a table's document that holds per-block values.
type part struct {
	// key is the key in the table's document, or "" when the document
	// itself is the object or list.
	key string
	// kind is how the part maps onto fields.
	kind partKind
	// field is the field the part sets (every kind but partSplit).
	field string
	// subs are the keys of a partSplit's per-block objects.
	subs []sub
	// keys are a partEnum's list keys, in the document's order.
	keys []string
	// states says whether a partMap's value goes under "states".
	states stateRule
}

// tableSpec is one dumped table: its name (the file it was dumped to,
// without ".json") and the parts of it that hold per-block values. Any
// other key of the document but "source" is kept as it is under "tables".
type tableSpec struct {
	// name is the table's name.
	name string
	// parts are the document's per-block parts.
	parts []part
}

// profileFields are the fields shared profiles group: the block property
// fields BDS keeps on every block (light, fire, explosion resistance,
// friction, destroy time), which whole families of blocks share.
var profileFields = []string{
	"light_emission", "light_dampening", "flame_odds", "burn_odds",
	"explosion_resistance", "friction", "destroy_time", "lava_flammable",
}

// specs are the tables blocks.json holds, in the order their fields are
// written.
func specs() []tableSpec {
	props := make([]sub, len(profileFields))
	for i, f := range profileFields {
		props[i] = sub{key: f, field: f, states: stateIfArray}
	}
	return []tableSpec{
		{name: "block_defaults", parts: []part{{kind: partMap, field: "default"}}},
		{name: "block_materials", parts: []part{{key: "blocks", kind: partMap, field: "material"}}},
		{name: "block_properties", parts: []part{{key: "blocks", kind: partSplit, subs: props}}},
		{name: "block_types", parts: []part{{key: "translucency", kind: partMap, field: "translucency"}}},
		{name: "block_type_flags", parts: []part{{key: "blocks", kind: partSplit, subs: []sub{
			{key: "properties", field: "type_properties"},
			{key: "material_flags", field: "material_flags"},
		}}}},
		{name: "block_solid", parts: []part{{key: "solid", kind: partList, field: "solid"}}},
		{name: "suffocating", parts: []part{{key: "suffocating", kind: partList, field: "suffocating"}}},
		{name: "climbable", parts: []part{{key: "climbable", kind: partList, field: "climbable"}}},
		{name: "block_push", parts: []part{
			{key: "solid", kind: partList, field: "push_solid"},
			{key: "stairs", kind: partList, field: "push_stairs"},
		}},
		{name: "block_path_rules", parts: []part{{key: "rules", kind: partMap, field: "path_rule"}}},
		{name: "precipitation", parts: []part{{kind: partEnum, field: "precipitation",
			keys: []string{"none", "obstruct_rain", "snowlogging"}}}},
		{name: "liquids", parts: []part{
			{key: "reaction", kind: partEnumMap, field: "liquid_reaction"},
			{key: "can_contain", kind: partList, field: "liquid_holder"},
			{key: "solid", kind: partList, field: "liquid_solid"},
			{key: "flow_by_shape", kind: partList, field: "liquid_flow_by_shape"},
			{key: "lava_blocking", kind: partList, field: "lava_blocking"},
		}},
		{name: "liquid_holders", parts: []part{{kind: partList, field: "liquid_holder"}}},
		{name: "piston_move", parts: []part{{kind: partEnum, field: "piston",
			keys: []string{"immovable", "breaks", "no_pull", "sticky"}}}},
		{name: "support", parts: []part{
			{key: "rules", kind: partMap, field: "support"},
			{key: "hang_from", kind: partList, field: "lantern_hang_from"},
			{key: "solid", kind: partList, field: "ladder_solid"},
		}},
		{name: "grass_cover", parts: []part{
			{key: "smother", kind: partList, field: "grass_smother"},
			{key: "dark_dies", kind: partList, field: "grass_dark_dies"},
			{key: "stairs", kind: partList, field: "grass_stairs"},
			{key: "slabs", kind: partList, field: "grass_slabs"},
		}},
		{name: "note_instruments", parts: []part{
			{key: "above", kind: partMap, field: "note_above"},
			{key: "below", kind: partMap, field: "note_below"},
		}},
		{name: "redstone_conductivity", parts: []part{{key: "blocks", kind: partSplit, subs: []sub{
			{key: "power", field: "redstone"},
			{key: "state", field: "redstone_state"},
			{key: "values", field: "redstone_values"},
		}}}},
		{name: "map_colors", parts: []part{{key: "blocks", kind: partSplit, subs: []sub{
			{key: "colour", field: "map_colour"},
			{key: "tint", field: "map_tint"},
			{key: "top", field: "map_top"},
			{key: "side", field: "map_side"},
			{key: "bed", field: "map_bed"},
		}}}},
		{name: "placement", parts: []part{{key: "blocks", kind: partSplit, subs: []sub{
			{key: "rule", field: "place_rule"},
			{key: "traits", field: "place_traits"},
		}}}},
		{name: "block_drops", parts: []part{{key: "blocks", kind: partSplit, subs: []sub{
			{key: "xp", field: "xp"},
			{key: "drops", field: "drops"},
		}}}},
		{name: "chest_obstruction", parts: []part{
			{key: "blocks", kind: partList, field: "chest_obstruction"},
			{key: "states", kind: partMap, field: "chest_obstruction", states: stateAlways},
		}},
		{name: "collision", parts: []part{
			{key: "blocks", kind: partSplit, subs: []sub{
				{key: "boxes", field: "collision"},
				{key: "states", field: "collision", states: stateAlways},
			}},
			{key: "computed", kind: partMap, field: "collision_computed"},
		}},
		{name: "connections", parts: []part{{key: "blocks", kind: partSplit, subs: []sub{
			{key: "faces", field: "connect_faces"},
			{key: "groups", field: "connect_groups"},
			{key: "states", field: "connections", states: stateAlways},
		}}}},
	}
}
