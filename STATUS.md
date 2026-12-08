# Status

Status as of 2026-12-08: in development, moving to BDS 1.26.70.3.

The `data` package serves `data/files/` (only the newest version is kept). Read from BDS 1.26.70.3:

- 25,047 block states of 1,507 blocks, read from the running server.
- 1,652 items (`items.json`, from the bds-dump add-on; every stack size checked against BDS memory).
  The Script API no longer lists `minecraft:block_actor_dynamic_properties` on items.
- Every vanilla behaviour pack file Helix reads, stacked as BDS stacks them. 1.26.70 ships no
  experimental packs that Helix reads: Drop 4 of 2026 (ice caves, icicles, ice crystals) is vanilla
  now, so `experiments/y_2026_drop_4/` is gone.
- Entities, their loot tables, spawn rules and data-driven item definitions (frostbite and ice ball
  among them).
- `bds/block_properties.json`: every state's light, flammability, explosion resistance, friction
  and destroy time.
- `bds/block_solid.json`, `bds/block_type_flags.json`, `bds/block_types.json`, `bds/item_flags.json`,
  `bds/collision.json` (895 fixed shapes, 612 computed, every one with its rule),
  `bds/mining.json` (unchanged rules; only the new blocks added).
- `bds/map_colors.json`: from 1.26.70 every block type carries a `minecraft:map_color` component
  and a block type has no colour of its own (beds take theirs from the block entity only).

Still from BDS 1.26.60.6 (or older; each file's `source` says which) until read again from
1.26.70.3: the registry packets in `bds/packets/` (items with network
IDs, creative inventory, crafting, biomes, entity identifiers, block definitions, voxel shapes,
jigsaw data) and every other `bds/` table. New 1.26.70 blocks and items are missing from those.

## BDS tables

| File | What it holds |
|---|---|
| `bds/block_properties.json` | Every state's light, flammability, explosion resistance, friction and destroy time, read from the running server |
| `bds/block_types.json` | Each block's translucency (BDS keeps it on the block type) |
| `bds/map_colors.json` | Each block's map colour as BDS's map render reads it: the map_color component's colour and tint method, or the block type's colour; log top and side colours; beds from their block entity |
| `bds/block_solid.json` | The blocks whose Block solid flag is set (full opaque blocks, which a respawn anchor's spawn search stands players on) |
| `bds/precipitation.json` | Each block's precipitation behaviour: what rain and snow do at it (fall through, stop, settle as snow, or snowlog) |
| `bds/compost.json` | The composter's item chances (BDS's built-in table, read from the running server) |
| `bds/biome_ids.json` | Every vanilla biome's numeric ID as BDS registers it |
| `bds/item_equipment.json` | Which items BDS lets a player wear in each armour slot, and which go in the offhand |
| `bds/mining.json` | What BDS's mining speed rules read: every block type's tags and whether it needs the right tool, each tool's tag and tier, the sword and shears block lists |
| `bds/break_place.json` | Each item's max damage, how it wears when breaking blocks, and the blocks a placed block may replace |
| `bds/collision.json` | The collision boxes of the blocks whose shape is fixed (stored as data in BDS, or a constant in its code), and for those whose shape BDS computes in code, the rule each follows |
| `bds/packets/` | The registry packets BDS sends every joining player: items with their network IDs, creative inventory, crafting, biomes, entity identifiers, the data-driven block definitions from StartGame, and the voxel shapes and jigsaw structure data sent before it |
