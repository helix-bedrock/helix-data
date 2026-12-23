package data

import (
	_ "embed"
	"encoding/json"
	"fmt"
)

//go:embed files/bds/particle_types.json
var particleTypes []byte

// ParticleTypes are the numbers of BDS's particle types by the names entity definitions write for
// them, such as mobspellambient. Each call decodes a fresh copy.
func ParticleTypes() (map[string]int32, error) {
	var doc struct {
		// Types are the names in the order of the numbers, empty for a type without one.
		Types []string `json:"types"`
	}
	if err := json.Unmarshal(particleTypes, &doc); err != nil {
		return nil, fmt.Errorf("data: particle types: %w", err)
	}
	types := make(map[string]int32, len(doc.Types))
	for number, name := range doc.Types {
		if name != "" {
			types[name] = int32(number) //nolint:gosec // about a hundred types
		}
	}
	return types, nil
}
