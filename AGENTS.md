# AGENTS.md

Rules for AI coding agents working in this repo. Also read the org-wide rules in
`../.github/AGENT_RULES.md` (online:
<https://github.com/helix-bedrock/.github/blob/main/AGENT_RULES.md>). Where they
disagree, this file wins for this repo.

## What this repo is

Game data for Helix generated from BDS, and the tools that generate it. It
holds data and small tools only; no engine code. `helix-bedrock/world` and the
engine read the files in `data/`.

## Commands

```bash
go build ./...
go vet ./...
golangci-lint run
go test -race ./...
go run ./cmd/blockstates convert -world <bds>/worlds/helixdump -out data/files -tables <tables folder>
go run ./cmd/blocktable -split <tables folder>                      # every table of blocks.json as its own file
go run ./cmd/blocktable -in <tables folder> -out data/files/blocks.json   # merge the dumped block tables
go run ./cmd/itemtable -split <item tables folder>                   # every table of items.json as its own file
go run ./cmd/blockstates items -log <bds console log> -out <item tables folder>
go run ./cmd/entities -bds <bds folder> -out data/files -tables <item tables folder>
go run ./cmd/itemtable -in <item tables folder> -out data/files/items.json   # merge the dumped item tables
go run ./cmd/jigsawtable -split <folder>       # or -in <folder> -out data/files/jigsaw.json
go run ./cmd/worldgentable -split <folder>     # or -in <folder> -out data/files/worldgen.json
go run ./cmd/vanilla -bds <bds folder> -out data/files
go run ./cmd/joinpackets -capture <join.jsonl> -out data/files/bds/packets
go generate ./blockname                # rewrite the name packages after data/files changes
```

## Layout

- `bds-dump/`: behaviour pack (Script API) that makes BDS save every block state into structures and print every item type with its stack size.
- `item/`: reads the item lines of the BDS console log and writes and reads the item list (the `items` table of `items.json`; `blockstates items` writes it to the item tables folder). Items the Script API cannot make (the written book) are `pinned` there with their values read from BDS in BDS.
- `blockstate/`: reads those structures (and structure_void from the chunk) from the world, writes `block_states.nbt`, and computes network hashes.
- `brarchive/`: reads the `.brarchive` files BDS packs behaviour pack folders into.
- `pack/`: stacks BDS's vanilla behaviour packs (`vanilla`, then `vanilla_<version>` oldest first, over `definitions/`) the way BDS does, unpacking their archives.
- `cmd/vanilla/`: writes `vanilla/` from the stacked packs: biomes, features, feature_rules, loot_tables, recipes, spawn_groups, structures, trading and worldgen, with `_provenance.tsv` naming each file's pack, and `experiments/<name>/` with each `experimental_*` pack's own files, unstacked (BDS loads an enabled experiment's pack above every vanilla pack).
- `cmd/entities/`: writes `entities.json` (through `entitytable.Build`: definitions, spawn rules, and loot_tables/entities and loot_tables/gameplay), and `item_definitions.json` (data-driven item definitions, such as bundles' storage components) to the item tables folder (`-tables`), from BDS's vanilla behaviour packs.
- `mcb/`: reads the binary (starting with the bytes 0x7F "MCB") form some item definitions take in `.brarchive` files into their JSON form. Components are named by the FNV-1a hash of their name, with fields in a fixed order; an unknown component fails the run, so add its fields to `components` when BDS adds one.
- `cmd/joinpackets/`: writes `bds/packets/` from a capture of a real join on BDS: the raw payloads of the registry packets, each checked to decode and encode back byte for byte.
- `cmd/blockstates/`: command line for the above, plus `experiments` to turn on experiment toggles in a world's level.dat. `convert` writes `block_defaults.json` to the dumped tables folder (`-tables`), not to `data/files`.
- `blocktable/`: reads and writes `data/files/blocks.json`, every per-block table read from BDS in one file (stdlib only, so the world generator uses it too). Each table keeps its name and dumped shape: `Table.Doc`/`Decode` give a table back exactly as dumped. In the file: `sources` (each table's provenance), `tables` (a table's keys that are not per block, such as the material list), `defaults` (a field's value for every block that does not set it), `profiles` (shared sets of the block property fields), `shared` (per-state value lists more than one block has) and `blocks` (per block only the fields that differ; `null` means "no value" where a default exists; `states` holds per-state values, or the name of a `shared` list). Field names and which table each comes from are in `blocktable/spec.go`; add a field there when a dump table gains a key.
- `internal/tablefile/`: the format and code `blocktable` and `itemtable` share (part kinds map/split/list/enum/enumMap/records, defaults, profiles, shared values, `Build`'s round-trip check); `internal/tablecmd/` the `-in/-out/-split` command line the table commands use.
- `internal/sectionfile/`: the format of the merged files whose tables keep their values as dumped (no defaults or profiles): `sources`, then one section per table (its document less `source`, one line per key, or per list or object element with `Lines: 2`), or tables keyed by the same names merged as fields of one entry per name. Values keep their dumped key order and number text; `Build` refuses unless every table comes back with the same values.
- `entitytable/`: reads and writes `data/files/entities.json` (stdlib only): `entities` (per entity identifier its `definition` and, if it has one, its `spawn_rules`, each pack file as it is) and `loot_tables` (by the path entity definitions name them by). Tables `entities`, `spawn_rules` and `entity_loot` come back through `Doc`/`Decode`.
- `jigsawtable/` and `cmd/jigsawtable/`: `data/files/jigsaw.json` (stdlib only), the tables `villages`, `ancient_city`, `bastion` and `trial_chambers`, one section each; `-in/-out/-split` like `cmd/itemtable`.
- `worldgentable/` and `cmd/worldgentable/`: `data/files/worldgen.json` (stdlib only), the tables `biome_ids` and `feature_rule_order`; `-in/-out/-split` likewise.
- `sinetable/`: the 65536-entry sine table BDS reads its angles through, equal bit for bit to a running BDS (checksum test); used by worldgen, entity and helix.
- `identifier/`: the `minecraft:` namespace and what is done with it: `Full` adds it to a bare name, `Short` takes it off (imports only strings).
- `blockfamily/`: the groups of blocks that only their name tells apart (`_button`, `standing_sign`), as typed suffixes with `Has` (imports only strings).
- `itemtable/`: reads and writes `data/files/items.json`, every per-item table read from BDS in one file, in the same format as `blocks.json` (stdlib only): `sources`, `tables` (enchantment definitions, banner and trim patterns, furnace cook times, mining tier tags and sword/shears lists, as dumped), `defaults`, `shared` (lists and objects, such as tag lists or a block's mining tags, more than one entry has; an entry's string value of such a field names one) and `items` (per item, or per block the item tables name, only the fields that differ). Field names are in `itemtable/spec.go`. The compost records come back sorted by item (their dumped order means nothing).
- `cmd/itemtable/`: `-in <folder> -out data/files/items.json` merges the 13 dumped item tables `itemtable.Tables` names (`items.json` from `blockstates items`, `item_definitions.json` from `cmd/entities`, the rest from the BDS dump scripts) and refuses to write unless every table comes back with the same values; `-split <folder>` writes them back out.
- `cmd/blocktable/`: `-in <folder> -out data/files/blocks.json` merges the dumped block tables (the 25 files `blocktable.Tables` names, `block_defaults.json` among them) and refuses to write unless every table comes back with the same values; `-split <folder>` writes the current tables back out, for a re-dump of some of them or as a dump script's previous table.
- `namecheck/`: finds string literals in Go code that should have a name. Every repo runs `namecheck.Check` as a test (`test/names`), with a debt file whose counts may only go down; `go run ./cmd/namecheck -v <repo>` inside the folder lists them. It is a module of its own without dependencies, so `go test ./...` in the root does not reach it: run its tests in its folder.
- `cmd/gennames/`: writes `blockname`, `itemname` (items that are not blocks), `entityname`, `biomename`, `effectname`, `enchantname` (these three without the `minecraft:` namespace), `featurename`, `structurename`, `commandname`, `commandenum` (the lists of words commands take), `commandword` (the words), `messagekey` (keys of the lines clients show in their own language) and `statename` (state names and every string state value, `Value...`) from `block_states.nbt`, the item list in `items.json` `entities.json`, `worldgen.json` and `bds/commands.json`; run with `go generate ./blockname`. These leaf packages import nothing and are public: the engine, plugin API and script API use them. Never edit their `names.go` by hand.
- `data/`: the `data` Go package, which embeds the current version's files so the engine can load them.
- `data/files/`: generated output. Never edit by hand. Dumped block tables are staged in a folder outside it and merged into `blocks.json`; dumped item tables likewise into `items.json`; the jigsaw and world generation tables into `jigsaw.json` and `worldgen.json`. `bds/` holds only `commands.json`, `message_keys.json` (written by `cmd/messagekeys` from the language file that comes with BDS), `particle_types.json`, `old_item_names.json`, `potions.json`, `painting_motives.json`, `explorer_maps.json`, `poi_types.json`, `poi_blocks.json` (written by `cmd/poiblocks`), `trial_spawner_configs.json` and the join packets (`packets/`).

## No hard-coded values (strict)

No raw strings, keys, IDs or numbers for things that have a name: use typed values, or one named
constant in the package that owns them. Values belong to their type as fields and methods, come from
the game data or a rule, and have one source; no copied code and no special cases. What a server
owner may want to change goes in the config. Never add a new one, fix what you touch. Full rule:
"No hard-coded values" in `../.github/AGENT_RULES.md`.

## Invariants: do not break these

1. Every file in `data/` comes from BDS, made by a tool in this repo or,
   for `bds/`, `jigsaw.json` and `worldgen.json`, read out of BDS with the
   workspace's dump skills. Data taken from BDS gets no `CREDITS.md`
   entry (decided by the maintainer, 2026-11-01).
2. `block_states.nbt` uses pmmp's `canonical_block_states.nbt` layout:
   little-endian NBT compounds `{name, states, version}` one after another.
   Boolean properties are bytes, numbers are int32.
3. Every state comes from BDS.
4. `data/files/` is complete on its own. BDS ships only the
   files that changed in each pack; `cmd/vanilla` stacks them so nothing
   that reads the data has to know about the older packs.

## Gotchas

- You can run BDS yourself if the person points you at a BDS folder; work on
  a copy so their worlds stay untouched. You still cannot join the game.
- `BlockPermutation.getAllStates()` returns legacy alias properties
  (`stone_type` on `minecraft:stone`) and `BlockStates` value lists are shared
  between blocks. Only what BDS saves in a structure is trusted.
- Placing blocks in the world makes BDS recompute neighbour properties (fence
  connections, stair corners); the add-on writes into empty structures
  instead (`structureManager.createEmpty`, `@minecraft/server` 2.10.0).
- Other palettes listed fire, redstone_wire and chorus_plant connection
  properties that BDS 1.26.52 never stores or sends. BDS 1.26.60 has them, so
  `data/files/` holds them.
- From 1.26.60 the add-on misses a few states (awake `creaking_heart`,
  `sculk_sensor_phase` 2) because saving a structure changes them. Read
  block states from the running server (`update-block-states` skill) and use
  the add-on only to check them.
- The server must be stopped with `stop`, or the structures never reach disk.
- `.brarchive` files list binary structures (`.nbt`, `.mcstructure`) as
  empty entries; the real file sits next to the archive. `pack` skips empty
  entries and lets plain files win within a pack.
- From 1.26.70 BDS ships some villager trade tables in the binary MCB form,
  which `mcb` cannot read (it knows item definitions only). Their items and
  quantities were checked to equal the 1.26.60 JSON, so `cmd/vanilla` keeps
  the JSON an earlier run wrote and says so on stderr and in
  `_provenance.tsv`; check any file it names by hand.
- BDS 1.26.52.3 builds desert villages with the base pack's three
  `desert_meeting_point_*.nbt`, not `vanilla_1.20.0`'s. `cmd/vanilla` pins
  them (`pinned`); add any other such file there with how it was measured.
