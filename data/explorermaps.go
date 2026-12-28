package data

import (
	_ "embed"
	"encoding/json"
	"fmt"
)

//go:embed files/bds/explorer_maps.json
var explorerMaps []byte

// ExplorerMap is a kind of explorer map: a map that leads to a structure.
type ExplorerMap struct {
	// Name is the destination loot tables and trades name, such as village_snowy.
	Name string `json:"name"`
	// OldName is another name they use for it, empty for none.
	OldName string `json:"old_name"`
	// Meta is the data value of the map item, which gives it its shown name and icon.
	Meta int16 `json:"meta"`
	// Marker is the decoration type of the target's marker.
	Marker uint8 `json:"marker"`
	// Structure is the structure searched for, a constant of package structurename.
	Structure string `json:"structure"`
	// BiomeTag is a tag the biome where the structure starts must have, empty for any.
	BiomeTag string `json:"biome_tag"`
	// NewChunks passes over structures that start in chunks the world already has.
	NewChunks bool `json:"new_chunks"`
	// Radius is how many placement cells out the search goes.
	Radius int32 `json:"radius"`
}

// ReadExplorerMaps reads the kinds of explorer maps. Each call decodes a fresh copy.
func ReadExplorerMaps() ([]ExplorerMap, error) {
	var doc struct {
		// Maps are the rows of the file.
		Maps []ExplorerMap `json:"maps"`
	}
	if err := json.Unmarshal(explorerMaps, &doc); err != nil {
		return nil, fmt.Errorf("data: explorer maps: %w", err)
	}
	return doc.Maps, nil
}
