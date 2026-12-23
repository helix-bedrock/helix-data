package data

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"fmt"

	"github.com/helix-bedrock/helix-data/commandenum"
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

// Command is what BDS says about one of its commands.
type Command struct {
	// Name is what is typed after the slash, one of package commandname.
	Name string `json:"name"`
	// Description is the key of the line the client shows with the command, or the line itself
	// for the few commands without a key.
	Description string `json:"description"`
	// Permission is the lowest permission level that may run the command: 0 anyone, 1 operators
	// in game, 2 admins, 3 the host, 4 the server's owner.
	Permission uint8 `json:"permission"`
	// Flags are the command's flags as clients are sent them; see WithoutCheats.
	Flags uint16 `json:"flags"`
	// Aliases are all names the command goes by, its own among them, nil when it has one.
	Aliases []string `json:"aliases"`
}

// flagWithoutCheats marks a command that works while the world's cheats are off.
const flagWithoutCheats = 1 << 7

// WithoutCheats reports whether players may run the command while the world's cheats are off.
func (c Command) WithoutCheats() bool { return c.Flags&flagWithoutCheats != 0 }

// OtherNames are the names of the command besides its own, in BDS's order.
func (c Command) OtherNames() []string {
	var out []string
	for _, name := range c.Aliases {
		if name != c.Name {
			out = append(out, name)
		}
	}
	return out
}

// CommandList is what BDS says about each of its commands, by name. Each call decodes a fresh copy.
func CommandList() (map[string]Command, error) {
	var doc struct {
		Commands []Command `json:"commands"`
	}
	if err := json.Unmarshal(commands, &doc); err != nil {
		return nil, fmt.Errorf("data: commands: %w", err)
	}
	list := make(map[string]Command, len(doc.Commands))
	for _, c := range doc.Commands {
		list[c.Name] = c
	}
	return list, nil
}

// CommandEnum names an enum of BDS's command list, the words one kind of argument takes: one of
// package commandenum.
type CommandEnum string

// The enums of the command list that are lists of game data.
const (
	// EnumFeatures are the features /place feature takes.
	EnumFeatures CommandEnum = commandenum.Features
	// EnumFeatureRules are the feature rules /place featurerule takes.
	EnumFeatureRules CommandEnum = commandenum.FeatureRules
	// EnumDamageCauses are the causes /damage takes.
	EnumDamageCauses CommandEnum = commandenum.DamageCause
	// EnumInputPermissions are the inputs /inputpermission locks.
	EnumInputPermissions CommandEnum = commandenum.Permission
	// EnumStructures are the structures /locate structure finds, a soft enum.
	EnumStructures CommandEnum = commandenum.StructureFeature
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
