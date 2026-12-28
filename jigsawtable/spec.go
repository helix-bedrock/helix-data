package jigsawtable

import "github.com/helix-bedrock/helix-data/internal/sectionfile"

// Table names, the files the BDS dump scripts write.
const (
	// TableVillages is the villages' pools, elements and block rules.
	TableVillages = "villages"
	// TableAncientCity is the ancient cities' pools, elements, block rules
	// and block sets.
	TableAncientCity = "ancient_city"
	// TableBastion is the bastions' pools, elements, block rules and block
	// sets.
	TableBastion = "bastion"
	// TableTrialChambers is the trial chambers' pools and processors.
	TableTrialChambers = "trial_chambers"
)

// schema is jigsaw.json's layout: one section per structure, each pool,
// element, rule list and processor list on a line of its own.
var schema = &sectionfile.Schema{
	Name: "jigsawtable",
	Specs: []sectionfile.Spec{
		{Name: TableVillages, Lines: 2},
		{Name: TableAncientCity, Lines: 2},
		{Name: TableBastion, Lines: 2},
		{Name: TableTrialChambers, Lines: 2},
	},
}
