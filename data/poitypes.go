package data

import (
	_ "embed"
	"encoding/json"
	"fmt"
)

//go:embed files/bds/poi_types.json
var poiTypes []byte

// The kinds of points of interest, the values of POIType.Kind.
const (
	// POIBed is a bed.
	POIBed = "bed"
	// POIMeeting is a bell, where villagers gather.
	POIMeeting = "meeting"
	// POIJob is a job site.
	POIJob = "job"
)

// POIType is a kind of point of interest: blocks villagers claim.
type POIType struct {
	// Name is "villager" for beds and bells, the profession for a job site.
	Name string `json:"name"`
	// Kind is POIBed, POIMeeting or POIJob.
	Kind string `json:"kind"`
	// Blocks are the blocks that are one, constants of package blockname.
	Blocks []string `json:"blocks"`
	// Capacity is how many villagers may own one.
	Capacity int32 `json:"capacity"`
	// Weight is its weight when a villager without a job picks a job site at random.
	Weight int32 `json:"weight"`
	// Radius is how near counts as there, in blocks.
	Radius float32 `json:"radius"`
	// UseBox makes villagers aim at the block's box instead of within Radius.
	UseBox bool `json:"use_box"`
	// Sound is the sound of working there, empty for none.
	Sound string `json:"sound"`
	// InitEvent is the entity event of a villager that claims it, empty for none.
	InitEvent string `json:"init_event"`
	// EndEvent is the entity event of a villager that loses it and may still change its job,
	// empty for none.
	EndEvent string `json:"end_event"`
}

// ReadPOITypes reads the kinds of points of interest. Each call decodes a fresh copy.
func ReadPOITypes() ([]POIType, error) {
	var doc struct {
		// Types are the rows of the file.
		Types []POIType `json:"types"`
	}
	if err := json.Unmarshal(poiTypes, &doc); err != nil {
		return nil, fmt.Errorf("data: points of interest: %w", err)
	}
	return doc.Types, nil
}
