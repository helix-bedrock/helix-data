package data

import (
	_ "embed"
	"encoding/json"
	"fmt"
)

//go:embed files/bds/goal_order.json
var goalOrder []byte

// ReadGoalOrder reads the goal components (minecraft:behavior.*) in the order BDS registers
// them. BDS adds the goals of one component group to a mob in this order, whatever their
// order in the entity file or their priority. Each call decodes a fresh copy.
func ReadGoalOrder() ([]string, error) {
	var doc struct {
		// Goals are the component names, first registered first.
		Goals []string `json:"goals"`
	}
	if err := json.Unmarshal(goalOrder, &doc); err != nil {
		return nil, fmt.Errorf("data: goal order: %w", err)
	}
	return doc.Goals, nil
}
