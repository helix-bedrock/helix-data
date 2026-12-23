package data

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"fmt"
)

//go:embed files/bds/commands.json
var commands []byte

// Commands is BDS's command list as it sends it to an operator: every command with its
// description, permission level, flags, aliases and overloads, each argument with its name,
// type and enum, and the enums and soft enums the arguments use. Lists the engine fills from
// its own registries (items, blocks, entity types, biomes, recipes) are left empty; see
// [CommandEnum.Values] for one enum. Helix
// generates its vanilla command syntax from it. Each call returns a fresh copy.
func Commands() []byte { return bytes.Clone(commands) }

// CommandEnum names an enum of BDS's command list: the words one kind of argument takes.
type CommandEnum string

// The enums of the command list that are lists of game data.
const (
	// EnumFeatures are the features /place feature takes.
	EnumFeatures CommandEnum = "features"
	// EnumFeatureRules are the feature rules /place featurerule takes.
	EnumFeatureRules CommandEnum = "featureRules"
	// EnumDamageCauses are the causes /damage takes.
	EnumDamageCauses CommandEnum = "DamageCause"
	// EnumInputPermissions are the inputs /inputpermission locks.
	EnumInputPermissions CommandEnum = "permission"
	// EnumStructures are the structures /locate structure finds, a soft enum.
	EnumStructures CommandEnum = "StructureFeature"
)

// Values are the enum's words in BDS's order, names with their namespace. It fails for an enum the
// command list does not have or leaves to the engine. Each call decodes a fresh copy.
func (e CommandEnum) Values() ([]string, error) {
	var doc struct {
		Enums     map[CommandEnum][]string `json:"enums"`
		SoftEnums map[CommandEnum][]string `json:"soft_enums"`
	}
	if err := json.Unmarshal(commands, &doc); err != nil {
		return nil, fmt.Errorf("data: commands: %w", err)
	}
	for _, list := range []map[CommandEnum][]string{doc.Enums, doc.SoftEnums} {
		if len(list[e]) != 0 {
			return list[e], nil
		}
	}
	return nil, fmt.Errorf("data: commands: enum %q has no values", e)
}
