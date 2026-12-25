<div align="center">

<img src=".github/helix-mark.svg" alt="Helix" width="120">

<p>
  <b>Minecraft: Bedrock Edition game data for Helix</b><br>
  Read from the official Bedrock Dedicated Server, with the tools that read it
</p>

[![Minecraft](https://img.shields.io/badge/minecraft-v1.26.70_(Bedrock)-black)](https://feedback.minecraft.net/hc/en-us/sections/360001186971-Release-Changelogs)
[![Go](https://img.shields.io/badge/go-1.26-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![License](https://img.shields.io/badge/license-noncommercial-orange)](LICENSE)
[![Status](https://img.shields.io/badge/status-in_development-orange)](STATUS.md)
[![Discord](https://img.shields.io/discord/1568071670097518763?label=discord&logo=discord&logoColor=white&color=5865F2)](https://discord.gg/Fbmc69Gqr7)

</div>

## Why helix-data?

A server that matches vanilla needs vanilla's data: every block state, item, entity, loot table,
recipe and world generation file, and the tables BDS keeps in memory. helix-data holds all of it
for the newest Minecraft version, in one place, so the engine and the libraries of
[Helix](https://github.com/helix-bedrock) never guess.

## How it is checked

Every file comes from BDS itself: block states and items from a dump the server makes of itself,
the behaviour pack files stacked the way BDS stacks them, and the tables read out of the
running server. Nothing is written by hand. What `data/files/` holds now, file by file:
[STATUS.md](STATUS.md).

## Quick Start

```shell
go get github.com/helix-bedrock/helix-data
```

```go
fsys := data.Files() // every generated file of the current version
```

## Packages

| Package | What it does |
|---|---|
| [`data`](data) | Embeds the generated files and reads them (`data.Files()`) |
| [`blockstate`](blockstate) | Reads the block states BDS saved for the dump; network hashes |
| [`item`](item) | Reads the item types the dump printed (the item list in `items.json`) |
| [`blocktable`](blocktable) | Reads and writes `blocks.json`, every per-block BDS table in one file |
| [`blockfamily`](blockfamily) | The groups of blocks that only their name tells apart, such as every button |
| [`itemtable`](itemtable) | Reads and writes `items.json`, every per-item BDS table in one file |
| [`olditem`](olditem) | The items that go by another name than they once did: what a template, loot table or trade calls them, what they are called now |
| [`entitytable`](entitytable) | Reads and writes `entities.json`: entity definitions, spawn rules and entity loot tables |
| [`jigsawtable`](jigsawtable) | Reads and writes `jigsaw.json`: the village, ancient city, bastion and trial chamber jigsaw tables |
| [`worldgentable`](worldgentable) | Reads and writes `worldgen.json`: biome IDs and the feature rule order |
| [`pack`](pack) | Stacks BDS's vanilla behaviour packs the way BDS does |
| [`brarchive`](brarchive) | Reads the `.brarchive` files BDS packs folders into |
| [`mcb`](mcb) | Reads the binary form some item definitions take |
| [`cmd/blockstates`](cmd/blockstates) | Writes `block_states.nbt`, `block_defaults.json` and the item list from the dump |
| [`cmd/blocktable`](cmd/blocktable) | Merges the dumped block tables into `blocks.json`, or splits it back out |
| [`cmd/itemtable`](cmd/itemtable) | Merges the dumped item tables into `items.json`, or splits it back out |
| [`cmd/jigsawtable`](cmd/jigsawtable) | Merges the dumped jigsaw tables into `jigsaw.json`, or splits it back out |
| [`cmd/worldgentable`](cmd/worldgentable) | Merges the dumped world generation tables into `worldgen.json`, or splits it back out |
| [`cmd/entities`](cmd/entities) | Writes `entities.json` (entities, their loot, spawn rules) and the item definitions |
| [`cmd/vanilla`](cmd/vanilla) | Writes the stacked vanilla behaviour pack files |
| [`cmd/joinpackets`](cmd/joinpackets) | Writes the registry packets of a captured BDS join |
| [`bds-dump`](bds-dump) | The BDS behaviour pack that dumps block states and items |

## Updating the data

1. Download BDS for the target version from minecraft.net and run it once.
2. Copy `bds-dump/` to `behavior_packs/helix-dump/` in the BDS folder.
3. In `server.properties`, set `level-name=helixdump` and
   `content-log-console-output-enabled=true`.
4. Create `worlds/helixdump/world_behavior_packs.json`:
   ```json
   [{ "pack_id": "6f2b8f0e-4c1a-4b7e-9a51-1d3c5e7a9b20", "version": [1, 0, 0] }]
   ```
5. Start BDS. When the console prints `HELIXDUMP-END` (a few seconds), type
   `stop` so the world is written to disk.
6. Convert it:
   ```bash
   go run ./cmd/blockstates convert -world <bds>/worlds/helixdump -out data/files -tables <block tables folder>
   go run ./cmd/blocktable -in <block tables folder> -out data/files/blocks.json
   ```
7. For items, save the BDS console output while the dump runs (for example
   `bedrock_server > out.log`) and convert it:
   ```bash
   go run ./cmd/itemtable -split <item tables folder>   # the current item tables, as files
   go run ./cmd/blockstates items -log out.log -out <item tables folder>
   ```
8. Entities, their loot tables, spawn rules and data-driven item definitions need no dump:
   they are read straight from the BDS folder. The item definitions go to the item tables
   folder; merge that folder into `items.json` once every item table in it is current:
   ```bash
   go run ./cmd/entities -bds <bds folder> -out data/files -tables <item tables folder>
   go run ./cmd/itemtable -in <item tables folder> -out data/files/items.json
   ```
9. The vanilla behaviour pack files (biomes, features, feature rules, all
   loot tables, recipes, spawn groups, structures, trading and jigsaw
   world generation) need no dump either. BDS ships one pack per game
   version holding only what changed; `cmd/vanilla` stacks them the way BDS
   does and writes one complete `data/files/vanilla/`:
   ```bash
   go run ./cmd/vanilla -bds <bds folder> -out data/files
   ```
   It also writes `data/files/experiments/<name>/`: the files of each
   experimental pack (`experimental_y_2026_drop_4` becomes `y_2026_drop_4`)
   on their own. BDS loads an enabled experiment's pack above every vanilla
   pack, so a reader puts these files over `vanilla/`.
   Go code reads them, and the command list and join packets in
   `data/files/bds/`, through `data.Files()`; the per-block tables in
   `data/files/blocks.json` through the `blocktable` package, the per-item
   tables in `data/files/items.json` through `itemtable`, entities, spawn
   rules and entity loot in `data/files/entities.json` through `entitytable`,
   the jigsaw tables in `data/files/jigsaw.json` through `jigsawtable` and
   the biome IDs and feature rule order in `data/files/worldgen.json` through
   `worldgentable` (and the `data` package's functions).
10. The jigsaw and world generation tables are read out of the running
   server with the workspace's dump scripts, one file per table
   (`villages.json`, `ancient_city.json`, `bastion.json`,
   `trial_chambers.json`; `biome_ids.json`, `feature_rule_order.json`).
   Split the current file into a folder, replace the tables read again and
   merge it back; the merge refuses unless every table comes back with the
   same values:
   ```bash
   go run ./cmd/jigsawtable -split <jigsaw tables folder>
   go run ./cmd/jigsawtable -in <jigsaw tables folder> -out data/files/jigsaw.json
   go run ./cmd/worldgentable -split <worldgen tables folder>
   go run ./cmd/worldgentable -in <worldgen tables folder> -out data/files/worldgen.json
   ```

### How the block dump works

The add-on writes every combination of every block's properties into
structures and saves them to the world. BDS stores each block in a structure
palette exactly as it would on disk, with its version number, and rejects
combinations a block does not have. `cmd/blockstates` reads those palettes
with `helix-bedrock/world`'s LevelDB.

`minecraft:structure_void` cannot be stored in a structure, so the add-on
places one in the world and the converter reads it from the chunk on disk.

### Notes from 1.26.60

BDS 1.26.60.6 adds `disc_press`, `ice_crystal` and `icicle`, and the
connection properties of `fire`, `redstone_wire` and `chorus_plant` (1,902
states added, 33 removed). The states were read from the running server
(the `update-block-states` skill) and checked against the add-on: the same
1,480 blocks and defaults. The add-on misses 7 states (awake
`creaking_heart`, `sculk_sensor_phase` 2) that BDS turns into other states
when saving a structure; 1.26.52's data has them too.

`blockstate.NetworkHash` computes the network ID of a state; its test pins
IDs BDS 1.26.52.3 sent to a client.

## Contributing

- **Found a wrong or missing file?** Open an [issue](https://github.com/helix-bedrock/helix-data/issues)
- **Want to contribute code?** Read the [contributing guide](https://github.com/helix-bedrock/.github/blob/main/CONTRIBUTING.md)
  and the [AI policy](https://github.com/helix-bedrock/.github/blob/main/AI_POLICY.md)

## License

Noncommercial use only: [PolyForm Noncommercial 1.0.0](LICENSE) with Helix's
[extra permissions](ADDITIONAL-PERMISSIONS.md). Anyone may use it, run servers with it
(even ones that make money) and sell their own plugins, but nobody may sell Helix or its
code. Helix's game behaviour is re-engineered from Minecraft's Bedrock Dedicated Server;
see [NOTICE.md](NOTICE.md). Not an official Minecraft product. Not approved by or
associated with Mojang or Microsoft.

The game data files belong to Mojang and are not covered by this license. Sources are
listed in [`CREDITS.md`](CREDITS.md).

