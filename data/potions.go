package data

import (
	_ "embed"
	"encoding/json"
	"fmt"
)

//go:embed files/bds/potions.json
var potions []byte

// Potion is a kind of potion; its number, the data value of potion items, is its place in the list.
type Potion struct {
	// Name is its name in translation keys and recipes, such as long_nightvision.
	Name string `json:"name"`
	// Effects are what drinking it gives, none for the potions other ones are brewed from.
	Effects []PotionEffect `json:"effects"`
}

// PotionEffect is an effect a potion gives.
type PotionEffect struct {
	// Effect is the effect's name, a constant of package effectname.
	Effect string `json:"effect"`
	// Ticks is how long it lasts, 1 for an effect that works at once.
	Ticks int32 `json:"ticks"`
	// Amplifier is its level less one.
	Amplifier int32 `json:"amplifier"`
}

// ReadPotions reads the potions in the order of their numbers. Each call decodes a fresh copy.
func ReadPotions() ([]Potion, error) {
	var doc struct {
		// Potions are the rows of the file.
		Potions []Potion `json:"potions"`
	}
	if err := json.Unmarshal(potions, &doc); err != nil {
		return nil, fmt.Errorf("data: potions: %w", err)
	}
	return doc.Potions, nil
}
