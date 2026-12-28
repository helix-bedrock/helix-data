package data

import (
	"fmt"
	"strings"

	"github.com/helix-bedrock/helix-data/identifier"
	"github.com/helix-bedrock/helix-data/itemtable"
)

// ShownNames gives the English names BDS shows for items and entity types in the answers of its
// commands, such as "Block of Coal" for minecraft:coal_block. The zero value knows only the rule
// most names follow ([TitleName]).
type ShownNames struct {
	// items are the names of the items that do not follow the rule, by item name.
	items map[string]string
	// byAux are the names of the items whose aux value changes the name, by item name: one per aux
	// value, from 0.
	byAux map[string][]string
	// entities are the names of the entity types that do not follow the rule, by identifier.
	entities map[string]string
}

// AllShownNames returns the shown names of [Version]. Each call decodes a fresh copy.
func AllShownNames() (ShownNames, error) {
	var doc struct {
		Items    map[string]string   `json:"items"`
		ByAux    map[string][]string `json:"by_aux"`
		Entities map[string]string   `json:"entities"`
	}
	if err := itemtable.Decode("shown_names", &doc); err != nil {
		return ShownNames{}, fmt.Errorf("data: shown names: %w", err)
	}
	return ShownNames{items: doc.Items, byAux: doc.ByAux, entities: doc.Entities}, nil
}

// ItemByAux is the name shown for an item whose aux value chooses it, such as a bed's colour; false
// for an item or an aux value without a name of its own.
func (n ShownNames) ItemByAux(name string, aux int16) (string, bool) {
	names := n.byAux[name]
	if aux < 0 || int(aux) >= len(names) {
		return "", false
	}
	return names[aux], true
}

// Item is the name shown for the named item, whatever its aux value.
func (n ShownNames) Item(name string) string { return shownName(n.items, name) }

// Entity is the name shown for an entity type.
func (n ShownNames) Entity(typ string) string { return shownName(n.entities, typ) }

// shownName is the listed name of id, the one that follows from it when it is not listed.
func shownName(listed map[string]string, id string) string {
	if name, ok := listed[identifier.Full(id)]; ok {
		return name
	}
	return TitleName(id)
}

// TitleName is the shown name that follows from an identifier: without its namespace, with spaces
// for its underscores and every word in capitals, so "minecraft:polar_bear" is "Polar Bear".
func TitleName(id string) string {
	if _, name, ok := strings.Cut(id, identifier.Separator); ok {
		id = name
	}
	words := strings.Split(id, "_")
	for i, w := range words {
		if w != "" {
			words[i] = strings.ToUpper(w[:1]) + w[1:]
		}
	}
	return strings.Join(words, " ")
}
