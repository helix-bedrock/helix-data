package worldgentable

import "github.com/helix-bedrock/helix-data/internal/sectionfile"

// Table names, the files the BDS dump scripts write.
const (
	// TableBiomeIDs is every vanilla biome's numeric ID, under "biomes".
	TableBiomeIDs = "biome_ids"
	// TableFeatureRuleOrder is the order feature rules run in within a
	// pass, under "rules".
	TableFeatureRuleOrder = "feature_rule_order"
)

// schema is worldgen.json's layout: one section per table, each biome and
// rule on a line of its own.
var schema = &sectionfile.Schema{
	Name: "worldgentable",
	Specs: []sectionfile.Spec{
		{Name: TableBiomeIDs, Lines: 2},
		{Name: TableFeatureRuleOrder, Lines: 2},
	},
}
