// Package itemtable reads and writes items.json, the one file in which
// helix-data keeps every per-item table read out of BDS: the item list
// (stack sizes, tags, components), the data-driven item definitions, and
// what BDS keeps per item for combat, equipment, wear, mining, enchanting,
// composting, smelting, jukeboxes and banners.
//
// Each table keeps its own name ("items", "mining", "enchantments"...) and
// its dumped JSON shape: [Table.Doc] rebuilds a table's document as the
// dump tools wrote it, and [Table.Decode] decodes it. items.json itself
// stores the tables per entry instead of per table: a "defaults" value
// for each field, "shared" lists and objects more than one entry has, and
// per entry only the fields that differ. Entries are keyed by identifier;
// besides items they include the blocks the item tables name (the mining
// tags of every block type, the blocks bookshelf power passes through, the
// replaceable blocks). Keys of a table that are not per entry (enchantment
// definitions, banner and trim patterns, furnace cook times, the mining
// tier tags and sword and shears lists) are kept as dumped under "tables".
// [Build] makes items.json from the dumped tables and checks that every
// table comes back unchanged.
//
// The package uses only the standard library.
package itemtable

import "github.com/helix-bedrock/helix-data/internal/tablefile"

// schema is items.json's layout.
var schema = &tablefile.Schema{
	Name:    "itemtable",
	Entries: "items",
	Specs:   specs(),
}

// specs are the tables items.json holds, in the order their fields are
// written.
func specs() []tablefile.Spec {
	return []tablefile.Spec{
		{
			Name: "items",
			Source: "bds-dump add-on: the item lines BDS prints to its console (Script API item types: " +
				"stack size, tags, components), plus the items pinned in helix-data's item package",
			Parts: []tablefile.Part{{Kind: tablefile.PartRecords, ID: "name", Subs: []tablefile.Sub{
				{Key: "maxStack", Field: "max_stack"},
				{Key: "tags", Field: "tags", Share: true},
				{Key: "components", Field: "components", Share: true},
				{Key: "hidden", Field: "hidden"},
			}}},
		},
		{
			Name: "item_definitions",
			Source: "BDS vanilla behaviour packs: every data-driven item definition, the packs layered " +
				"as BDS layers them (cmd/entities)",
			Parts: []tablefile.Part{{Kind: tablefile.PartMap, Field: "definition"}},
		},
		{Name: "item_flags", Parts: []tablefile.Part{
			{Key: "fire_resistant", Kind: tablefile.PartList, Field: "fire_resistant"},
			{Key: "hand_equipped", Kind: tablefile.PartList, Field: "hand_equipped"},
		}},
		{Name: "item_equipment", Parts: []tablefile.Part{
			{Key: "armorSlots", Kind: tablefile.PartMap, Field: "armor_slot"},
			{Key: "offhand", Kind: tablefile.PartList, Field: "offhand"},
			{Key: "bodyArmor", Kind: tablefile.PartList, Field: "body_armor"},
		}},
		{Name: "item_combat", Parts: []tablefile.Part{
			{Key: "damage", Kind: tablefile.PartMap, Field: "damage"},
			{Key: "armor", Kind: tablefile.PartSplit, Subs: []tablefile.Sub{
				{Key: "protection", Field: "armor_protection"},
				{Key: "toughness", Field: "armor_toughness"},
				{Key: "knockback", Field: "armor_knockback"},
			}},
			{Key: "hit_wear_one", Kind: tablefile.PartList, Field: "hit_wear_one"},
		}},
		{Name: "break_place", Parts: []tablefile.Part{
			{Key: "items", Kind: tablefile.PartSplit, Subs: []tablefile.Sub{
				{Key: "maxDamage", Field: "max_damage"},
				{Key: "rule", Field: "wear_rule"},
			}},
			{Key: "replaceable", Kind: tablefile.PartList, Field: "replaceable"},
			{Key: "notReplacedBy", Kind: tablefile.PartMap, Field: "not_replaced_by", Share: true},
		}},
		{Name: "mining", Parts: []tablefile.Part{
			{Key: "items", Kind: tablefile.PartSplit, Subs: []tablefile.Sub{
				{Key: "rule", Field: "mining_rule"},
				{Key: "tag", Field: "mining_tag"},
				{Key: "tier", Field: "mining_tier"},
				{Key: "speed", Field: "mining_speed"},
			}},
			{Key: "blocks", Kind: tablefile.PartMap, Field: "mining_block", Share: true},
		}},
		{Name: "enchantments", Parts: []tablefile.Part{
			{Key: "items", Kind: tablefile.PartSplit, Subs: []tablefile.Sub{
				{Key: "slot", Field: "enchant_slot"},
				{Key: "value", Field: "enchant_value"},
			}},
			{Key: "repair", Kind: tablefile.PartMap, Field: "repair_with", Share: true},
			{Key: "transmit", Kind: tablefile.PartList, Field: "enchant_transmit"},
		}},
		{Name: "compost", Parts: []tablefile.Part{
			{Key: "chances", Kind: tablefile.PartRecords, ID: "item", AnyOrder: true, Subs: []tablefile.Sub{
				{Key: "chance", Field: "compost"},
			}},
		}},
		{Name: "furnace", Parts: []tablefile.Part{
			{Key: "fuel", Kind: tablefile.PartMap, Field: "fuel"},
			{Key: "fuel_seconds", Kind: tablefile.PartMap, Field: "fuel_seconds"},
			{Key: "xp", Kind: tablefile.PartMap, Field: "smelt_xp"},
		}},
		{
			Name: "music_discs",
			Source: "BDS 1.26.70.3 Linux, read at runtime under gdb: each music disc's record component " +
				"(sound event, seconds it plays, comparator signal)",
			Parts: []tablefile.Part{{Kind: tablefile.PartSplit, Subs: []tablefile.Sub{
				{Key: "sound", Field: "disc_sound"},
				{Key: "seconds", Field: "disc_seconds"},
				{Key: "signal", Field: "disc_signal"},
			}}},
		},
		{
			Name: "damage_absorption",
			Source: "BDS 1.26.70.3 Linux, measured on the wire: every damage cause of /damage once on a wolf in armour, " +
				"then hits of 1 until it broke",
			Parts: []tablefile.Part{{Kind: tablefile.PartMap, Field: "absorption"}},
		},
		{Name: "banner", Parts: []tablefile.Part{
			{Key: "dyes", Kind: tablefile.PartMap, Field: "dye_colour"},
			{Key: "pattern_items", Kind: tablefile.PartMap, Field: "banner_pattern"},
		}},
		{Name: "trim"},
		{
			Name: "shown_names",
			Source: "the answers of BDS's commands (/give, /kill): the name shown for each item and entity type, " +
				"listed where it does not follow the identifier",
			Parts: []tablefile.Part{
				{Key: "items", Kind: tablefile.PartMap, Field: "shown_name"},
				{Key: "by_aux", Kind: tablefile.PartMap, Field: "shown_by_aux"},
			},
		},
	}
}
