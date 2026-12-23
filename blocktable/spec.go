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

import "github.com/helix-bedrock/helix-data/internal/tablefile"

// profileFields are the fields shared profiles group: the block property
// fields BDS keeps on every block (light, fire, explosion resistance,
// friction, destroy time), which whole families of blocks share.
var profileFields = []string{
	"light_emission", "light_dampening", "flame_odds", "burn_odds",
	"explosion_resistance", "friction", "destroy_time", "lava_flammable",
}

// schema is blocks.json's layout.
var schema = &tablefile.Schema{
	Name:          "blocktable",
	Entries:       "blocks",
	Specs:         specs(),
	ProfileFields: profileFields,
}

// specs are the tables blocks.json holds, in the order their fields are
// written.
func specs() []tablefile.Spec {
	props := make([]tablefile.Sub, len(profileFields))
	for i, f := range profileFields {
		props[i] = tablefile.Sub{Key: f, Field: f, States: tablefile.StateIfArray}
	}
	return []tablefile.Spec{
		{Name: "block_defaults", Parts: []tablefile.Part{{Kind: tablefile.PartMap, Field: "default"}}},
		{Name: "block_materials", Parts: []tablefile.Part{{Key: "blocks", Kind: tablefile.PartMap, Field: "material"}}},
		{Name: "block_properties", Parts: []tablefile.Part{{Key: "blocks", Kind: tablefile.PartSplit, Subs: props}}},
		{Name: "block_types", Parts: []tablefile.Part{{Key: "translucency", Kind: tablefile.PartMap, Field: "translucency"}}},
		{Name: "block_type_flags", Parts: []tablefile.Part{{Key: "blocks", Kind: tablefile.PartSplit, Subs: []tablefile.Sub{
			{Key: "properties", Field: "type_properties"},
			{Key: "material_flags", Field: "material_flags"},
		}}}},
		{Name: "block_solid", Parts: []tablefile.Part{{Key: "solid", Kind: tablefile.PartList, Field: "solid"}}},
		{Name: "suffocating", Parts: []tablefile.Part{{Key: "suffocating", Kind: tablefile.PartList, Field: "suffocating"}}},
		{Name: "climbable", Parts: []tablefile.Part{{Key: "climbable", Kind: tablefile.PartList, Field: "climbable"}}},
		{Name: "block_push", Parts: []tablefile.Part{
			{Key: "solid", Kind: tablefile.PartList, Field: "push_solid"},
			{Key: "stairs", Kind: tablefile.PartList, Field: "push_stairs"},
		}},
		{Name: "block_path_rules", Parts: []tablefile.Part{{Key: "rules", Kind: tablefile.PartMap, Field: "path_rule"}}},
		{Name: "precipitation", Parts: []tablefile.Part{{Kind: tablefile.PartEnum, Field: "precipitation",
			Keys: []string{"none", "obstruct_rain", "snowlogging"}}}},
		{Name: "liquids", Parts: []tablefile.Part{
			{Key: "reaction", Kind: tablefile.PartEnumMap, Field: "liquid_reaction"},
			{Key: "can_contain", Kind: tablefile.PartList, Field: "liquid_holder"},
			{Key: "solid", Kind: tablefile.PartList, Field: "liquid_solid"},
			{Key: "flow_by_shape", Kind: tablefile.PartList, Field: "liquid_flow_by_shape"},
			{Key: "lava_blocking", Kind: tablefile.PartList, Field: "lava_blocking"},
		}},
		{Name: "liquid_holders", Parts: []tablefile.Part{{Kind: tablefile.PartList, Field: "liquid_holder"}}},
		{Name: "piston_move", Parts: []tablefile.Part{{Kind: tablefile.PartEnum, Field: "piston",
			Keys: []string{"immovable", "breaks", "no_pull", "sticky"}}}},
		{Name: "support", Parts: []tablefile.Part{
			{Key: "rules", Kind: tablefile.PartMap, Field: "support"},
			{Key: "hang_from", Kind: tablefile.PartList, Field: "lantern_hang_from"},
			{Key: "solid", Kind: tablefile.PartList, Field: "ladder_solid"},
		}},
		{Name: "grass_cover", Parts: []tablefile.Part{
			{Key: "smother", Kind: tablefile.PartList, Field: "grass_smother"},
			{Key: "dark_dies", Kind: tablefile.PartList, Field: "grass_dark_dies"},
			{Key: "stairs", Kind: tablefile.PartList, Field: "grass_stairs"},
			{Key: "slabs", Kind: tablefile.PartList, Field: "grass_slabs"},
		}},
		{Name: "note_instruments", Parts: []tablefile.Part{
			{Key: "above", Kind: tablefile.PartMap, Field: "note_above"},
			{Key: "below", Kind: tablefile.PartMap, Field: "note_below"},
		}},
		{Name: "redstone_conductivity", Parts: []tablefile.Part{{Key: "blocks", Kind: tablefile.PartSplit, Subs: []tablefile.Sub{
			{Key: "power", Field: "redstone"},
			{Key: "state", Field: "redstone_state"},
			{Key: "values", Field: "redstone_values"},
		}}}},
		{Name: "map_colors", Parts: []tablefile.Part{{Key: "blocks", Kind: tablefile.PartSplit, Subs: []tablefile.Sub{
			{Key: "colour", Field: "map_colour"},
			{Key: "tint", Field: "map_tint"},
			{Key: "top", Field: "map_top"},
			{Key: "side", Field: "map_side"},
			{Key: "bed", Field: "map_bed"},
		}}}},
		{Name: "placement", Parts: []tablefile.Part{{Key: "blocks", Kind: tablefile.PartSplit, Subs: []tablefile.Sub{
			{Key: "rule", Field: "place_rule"},
			{Key: "traits", Field: "place_traits"},
		}}}},
		{Name: "block_drops", Parts: []tablefile.Part{{Key: "blocks", Kind: tablefile.PartSplit, Subs: []tablefile.Sub{
			{Key: "xp", Field: "xp"},
			{Key: "drops", Field: "drops"},
		}}}},
		{Name: "chest_obstruction", Parts: []tablefile.Part{
			{Key: "blocks", Kind: tablefile.PartList, Field: "chest_obstruction"},
			{Key: "states", Kind: tablefile.PartMap, Field: "chest_obstruction", States: tablefile.StateAlways},
		}},
		{Name: "collision", Parts: []tablefile.Part{
			{Key: "blocks", Kind: tablefile.PartSplit, Subs: []tablefile.Sub{
				{Key: "boxes", Field: "collision"},
				{Key: "states", Field: "collision", States: tablefile.StateAlways},
			}},
			{Key: "computed", Kind: tablefile.PartMap, Field: "collision_computed"},
		}},
		{Name: "lang_keys", Parts: []tablefile.Part{{Key: "keys", Kind: tablefile.PartMap, Field: "lang_key"}}},
		{Name: "connections", Parts: []tablefile.Part{{Key: "blocks", Kind: tablefile.PartSplit, Subs: []tablefile.Sub{
			{Key: "faces", Field: "connect_faces"},
			{Key: "groups", Field: "connect_groups"},
			{Key: "states", Field: "connections", States: tablefile.StateAlways},
		}}}},
	}
}
