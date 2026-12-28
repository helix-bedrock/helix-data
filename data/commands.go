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
	// OfClient is a command clients have themselves: BDS runs it but does not list it (/help).
	OfClient bool `json:"client"`
	// Overloads are the ways to call it, in BDS's order.
	Overloads []CommandOverload `json:"overloads"`
}

// CommandOverload is one way to call a command.
type CommandOverload struct {
	// Arguments are what is typed after the command's name, in order.
	Arguments []CommandArgument `json:"params"`
}

// CommandArgument is one argument of a command as clients are sent it.
type CommandArgument struct {
	// Name is what the client calls the argument, such as mode.
	Name string `json:"name"`
	// Enum is the list its words come from, one of package commandenum; empty for an argument
	// that is no word of a list.
	Enum CommandEnum `json:"enum"`
	// Options are the argument's options as clients are sent them; see ShownByWords.
	Options uint8 `json:"options"`
}

// optionShownByWords marks an argument that clients show by the words it takes, not by its name.
const optionShownByWords = 1 << 0

// ShownByWords reports whether clients show the argument by the words it takes, such as
// <eyes|feet>, and not by its name and its list's.
func (a CommandArgument) ShownByWords() bool { return a.Options&optionShownByWords != 0 }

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

// FixedWords are the arguments of the command that take one word only, by that word: "add" of /time
// is the argument mode with the list TimeModeAdd. enums are the lists of [CommandEnums]. A word
// that stands for different arguments in different overloads is left out.
func (c Command) FixedWords(enums map[CommandEnum][]string) map[string]CommandArgument {
	fixed, several := map[string]CommandArgument{}, map[string]bool{}
	for _, o := range c.Overloads {
		for _, a := range o.Arguments {
			words := enums[a.Enum]
			if len(words) != 1 {
				continue
			}
			if old, ok := fixed[words[0]]; ok && old != a {
				several[words[0]] = true
			}
			fixed[words[0]] = a
		}
	}
	for word := range several {
		delete(fixed, word)
	}
	return fixed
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

// CommandNames is how the names a command takes differ from the names of the game's things.
type CommandNames struct {
	// Unlisted are the names BDS takes but has clients leave out of their suggestions, such as an
	// item's old names. BDS leaves out every name with its namespace as well.
	Unlisted []string
	// Withheld are the full names of the things the command does not take.
	Withheld []string
}

// CommandNameLists are the CommandNames of the lists the engine fills, by the list: blocks, items,
// entity types and biomes. Each call decodes a fresh copy.
func CommandNameLists() (map[CommandEnum]CommandNames, error) {
	var doc struct {
		Unlisted map[CommandEnum][]string `json:"unlisted"`
		Withheld map[CommandEnum][]string `json:"withheld"`
	}
	if err := json.Unmarshal(commands, &doc); err != nil {
		return nil, fmt.Errorf("data: commands: %w", err)
	}
	lists := map[CommandEnum]CommandNames{}
	for enum, words := range doc.Unlisted {
		lists[enum] = CommandNames{Unlisted: words}
	}
	for enum, words := range doc.Withheld {
		l := lists[enum]
		l.Withheld = words
		lists[enum] = l
	}
	return lists, nil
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
// command list does not have or leaves to the engine. Each call decodes a fresh copy; a program
// that wants several takes CommandEnums.
func (e CommandEnum) Values() ([]string, error) {
	enums, err := CommandEnums()
	if err != nil {
		return nil, err
	}
	if words, ok := enums[e]; ok {
		return words, nil
	}
	return nil, fmt.Errorf("data: commands: enum %q has no values", e)
}

// CommandEnums are the words of every enum of the command list, soft ones too, in BDS's order. The
// ones left to the engine are not in it. Each call decodes a fresh copy.
func CommandEnums() (map[CommandEnum][]string, error) {
	var doc struct {
		Enums     map[CommandEnum][]string `json:"enums"`
		SoftEnums map[CommandEnum][]string `json:"soft_enums"`
	}
	if err := json.Unmarshal(commands, &doc); err != nil {
		return nil, fmt.Errorf("data: commands: %w", err)
	}
	enums := make(map[CommandEnum][]string, len(doc.Enums)+len(doc.SoftEnums))
	for _, list := range []map[CommandEnum][]string{doc.Enums, doc.SoftEnums} {
		for e, words := range list {
			if len(words) != 0 {
				enums[e] = words
			}
		}
	}
	return enums, nil
}
