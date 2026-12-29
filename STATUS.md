# Status

Status as of 2026-12-08: in development, moving to BDS 1.26.70.3.

The `data` package serves `data/files/` (only the newest version is kept). Read from BDS 1.26.70.3:

- 25,047 block states of 1,507 blocks, read from the running server.
- 1,652 items (the item list in `items.json`, from the bds-dump add-on; every stack size checked
  against BDS memory).
  The Script API no longer lists `minecraft:block_actor_dynamic_properties` on items.
- Every vanilla behaviour pack file Helix reads, stacked as BDS stacks them. 1.26.70 ships no
  experimental packs that Helix reads: Drop 4 of 2026 (ice caves, icicles, ice crystals) is vanilla
  now, so `experiments/y_2026_drop_4/` is gone.
- Entities, their loot tables, spawn rules and data-driven item definitions (frostbite and ice ball
  among them).
- In `blocks.json`: block_properties (every state's light, flammability, explosion resistance,
  friction and destroy time), block_solid, block_type_flags, block_types, collision (895 fixed
  shapes, 612 computed, every one with its rule) and map_colors (from 1.26.70 every block type
  carries a `minecraft:map_color` component and a block type has no colour of its own; beds take
  theirs from the block entity only).
- In `items.json`: item_flags, mining (unchanged rules; only the new blocks added), item_combat,
  item_equipment, break_place, compost, enchantments, furnace, music_discs, damage_absorption, trim and banner.

Still from BDS 1.26.60.6 (or older; each file's `source` says which) until read again from
1.26.70.3: the registry packets in `bds/packets/` (items with network
IDs, creative inventory, crafting, biomes, entity identifiers, block definitions, voxel shapes,
jigsaw data), the tables in `jigsaw.json` and `worldgen.json` and every other table in
`blocks.json` (each table's `source` says which). New 1.26.70 blocks
and items are missing from those.

## BDS tables

Every per-block table is in `blocks.json` (package `blocktable`, written by `cmd/blocktable`
from the dumped tables): block_defaults (each block's default state), block_materials,
block_properties (every state's light, flammability, explosion resistance, friction and destroy
time), block_types (translucency), block_type_flags, block_solid, suffocating, climbable,
block_push, block_path_rules, precipitation (what rain and snow do at each block), liquids,
liquid_holders, piston_move, support, grass_cover, note_instruments, redstone_conductivity,
map_colors (the map_color component's colour and tint method; log top and side colours; beds from
their block entity), placement, block_drops, chest_obstruction, collision (the boxes of the blocks
whose shape is fixed, and for those whose shape BDS computes in code, the rule each follows) connections
and lang_keys (the text clients name a block by, where it does not follow the name). Each table's provenance is under `sources` in the file.

Every per-item table is in `items.json` (package `itemtable`, written by `cmd/itemtable` from the
dumped tables): items (the item list: stack size, tags, components), item_definitions (the
data-driven item definitions from the behaviour packs), item_flags, item_equipment, item_combat,
break_place, mining (with every block type's mining tags), enchantments, compost, furnace,
music_discs, damage_absorption (worn items that take their wearer's hits), banner, trim and shown_names (the names of items and entity types in command answers). Entries are keyed by identifier, items and the blocks those tables
name; keys that are not per entry (enchantment definitions, banner and trim patterns, furnace cook
times, the mining tier tags and sword and shears lists) are kept as dumped. Each table's
provenance is under `sources`.

| File | What it holds |
|---|---|
| `blocks.json` | The per-block tables above, one entry per block: a default for each field, shared profiles of the block property fields, and per block only what differs |
| `entities.json` | Every vanilla entity definition with its spawn rules file, one entry per entity, and every loot table an entity names (loot_tables/entities and loot_tables/gameplay) by path, each pack file kept as it is (package `entitytable`, written by `cmd/entities`) |
| `jigsaw.json` | The jigsaw tables BDS registers for villages, ancient cities, bastions and trial chambers, one section per structure: pools, elements, block rules and sets, processors (package `jigsawtable`, merged by `cmd/jigsawtable`) |
| `worldgen.json` | Every vanilla biome's numeric ID as BDS registers it (`biome_ids`) and the order feature rules run in within a pass (`feature_rule_order`) (package `worldgentable`, merged by `cmd/worldgentable`) |
| `bds/commands.json` | The command list BDS sends |
| `bds/message_keys.json` | Keys of the lines clients show in their own language |
| `bds/potions.json` | Every potion: its number, name and effects |
| `bds/painting_motives.json` | The pictures of paintings, in the order placing draws from them |
| `bds/explorer_maps.json` | Where explorer maps lead: structure, biome tag, marker and reach of each |
| `bds/trial_spawner_configs.json` | What the trial spawners of trial chambers spawn, how fast and what they give |
| `bds/poi_types.json` | The points of interest of villagers: blocks, capacity, weight, sound and events of each |
| `bds/poi_blocks.json` | The points of interest the world keeps by position (`/locate poi`): blocks, tickets, range and tags of each |
| `bds/skin_models.bin` | The SHA-512 sums of the skin models the game sells, 64 bytes each in ascending order, by which the server trusts them (`data.SoldSkinModel`); only sums, no models. From 1.26.70.3 |
| `items.json` | The per-item tables above, one entry per item or block: a default for each field, shared lists and objects, and per entry only what differs |
| `bds/packets/` | The registry packets BDS sends every joining player: items with their network IDs, creative inventory, crafting, biomes, entity identifiers, the data-driven block definitions from StartGame, the camera presets, aim assist presets and splines, and the voxel shapes and jigsaw structure data sent before it |
