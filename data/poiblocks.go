package data

import (
	_ "embed"
	"encoding/json"
	"fmt"
)

//go:embed files/bds/poi_blocks.json
var poiBlocks []byte

// POIBlock is a type of point of interest the world keeps by position, from the game's own
// definitions: what the poi.<dimension>.regions keys hold and /locate poi finds. The points
// villages hand out are a table of their own, POIType.
type POIBlock struct {
	// Name is the type's name, such as minecraft:home.
	Name string `json:"name"`
	// Tickets is how many mobs one can take in at once, saved with each point; 0 for one no mob
	// lives or works at.
	Tickets uint8 `json:"tickets"`
	// Range is how near counts as there, in blocks.
	Range uint8 `json:"range"`
	// Blocks are the blocks that are one, constants of package blockname.
	Blocks []string `json:"blocks"`
	// Tags are the groups the type is in, without the #, such as minecraft:village.
	Tags []string `json:"tags,omitempty"`
}

// POIBlockFile is the file ReadPOIBlocks reads, as cmd/poiblocks writes it.
type POIBlockFile struct {
	// Note explains the file.
	Note string `json:"note"`
	// Version is the game version the types are from.
	Version string `json:"version"`
	// Types are the types in the order of the ids a new world gives them, from 0.
	Types []POIBlock `json:"types"`
}

// ReadPOIBlocks reads the types of points of interest the world keeps, in the order of the ids
// a new world gives them. Each call decodes a fresh copy.
func ReadPOIBlocks() ([]POIBlock, error) {
	var doc POIBlockFile
	if err := json.Unmarshal(poiBlocks, &doc); err != nil {
		return nil, fmt.Errorf("data: points of interest by position: %w", err)
	}
	return doc.Types, nil
}
