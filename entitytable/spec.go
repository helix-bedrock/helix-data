package entitytable

import "github.com/helix-bedrock/helix-data/internal/sectionfile"

// Table names, the files cmd/entities dumped before they were merged.
const (
	// TableEntities is every entity definition, keyed by identifier.
	TableEntities = "entities"
	// TableSpawnRules is every spawn rule file, keyed by entity identifier.
	TableSpawnRules = "spawn_rules"
	// TableLoot is every loot table an entity names (loot_tables/entities
	// and loot_tables/gameplay), keyed by path.
	TableLoot = "entity_loot"
)

// schema is entities.json's layout: the definitions and spawn rules as
// fields of one entry per entity, the loot tables in a section of their
// own, one line per entry or table.
var schema = &sectionfile.Schema{
	Name: "entitytable",
	Specs: []sectionfile.Spec{
		{
			Name:    TableEntities,
			Source:  "BDS vanilla behaviour packs: every entity definition, the packs layered as BDS layers them (cmd/entities)",
			Section: "entities",
			Field:   "definition",
		},
		{
			Name:    TableSpawnRules,
			Source:  "BDS vanilla behaviour packs: every entity's spawn rules file, the packs layered as BDS layers them (cmd/entities)",
			Section: "entities",
			Field:   "spawn_rules",
		},
		{
			Name:    TableLoot,
			Source:  "BDS vanilla behaviour packs: loot_tables/entities and loot_tables/gameplay, keyed by path, the packs layered as BDS layers them (cmd/entities)",
			Section: "loot_tables",
			Lines:   1,
		},
	},
}
