package data

import (
	_ "embed"
	"encoding/json"
	"fmt"
)

//go:embed files/bds/command_item_names.json
var commandItemNames []byte

// CommandItemNames are the old item names the game's commands still take, all with their namespace.
type CommandItemNames struct {
	// Listed are the names the game's item list has with and without the namespace, in its order.
	Listed []string `json:"listed"`
	// ListedShort are the names the item list has only without the namespace, in its order.
	ListedShort []string `json:"listed_short"`
	// Split are the names that became one item per data value and whose first item still takes
	// all those values: white_wool 1 is orange wool.
	Split []string `json:"split"`
	// OddData are the items of the data values that do not follow the upgrades of old blocks, by
	// the old name and the data value.
	OddData map[string]map[int16]string `json:"odd_data"`
}

// ReadCommandItemNames reads the old item names of commands. Each call decodes a fresh copy.
func ReadCommandItemNames() (*CommandItemNames, error) {
	n := &CommandItemNames{}
	if err := json.Unmarshal(commandItemNames, n); err != nil {
		return nil, fmt.Errorf("data: command item names: %w", err)
	}
	return n, nil
}
