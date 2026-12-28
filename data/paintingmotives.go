package data

import (
	_ "embed"
	"encoding/json"
	"fmt"
)

//go:embed files/bds/painting_motives.json
var paintingMotives []byte

// PaintingMotive is a picture a painting shows.
type PaintingMotive struct {
	// Name is the name clients know it by and worlds keep.
	Name string `json:"name"`
	// Width and Height are its size in pixels, 16 to a block.
	Width  int32 `json:"width"`
	Height int32 `json:"height"`
	// Placeable says a placed painting may draw it.
	Placeable bool `json:"placeable"`
}

// ReadPaintingMotives reads the motives in the order placing a painting draws from. Each call
// decodes a fresh copy.
func ReadPaintingMotives() ([]PaintingMotive, error) {
	var doc struct {
		// Motives are the rows of the file.
		Motives []PaintingMotive `json:"motives"`
	}
	if err := json.Unmarshal(paintingMotives, &doc); err != nil {
		return nil, fmt.Errorf("data: painting motives: %w", err)
	}
	return doc.Motives, nil
}
