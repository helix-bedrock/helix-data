package data

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"strings"
)

//go:embed files/bds/old_item_names.json
var oldItemNames []byte

// OldItemNames are the item names from before they changed. Loot tables, trades and entity
// definitions still use them.
type OldItemNames struct {
	// Names are the current names by the old ones, both with their namespace, the old in lower case.
	Names map[string]string `json:"names"`
	// ByData are the old names that became one item per data value: the current names in data order.
	ByData map[string][]string `json:"by_data"`
}

// ReadOldItemNames reads the old item names. Each call decodes a fresh copy.
func ReadOldItemNames() (*OldItemNames, error) {
	n := &OldItemNames{}
	if err := json.Unmarshal(oldItemNames, n); err != nil {
		return nil, fmt.Errorf("data: old item names: %w", err)
	}
	return n, nil
}

// Current is the name an item goes by now, for a name with its namespace in any case and its data
// value. byData says the data value chose the item and so means nothing more: a value past the
// list, or below 0 for none, chooses the first. A name that never changed comes back as it is.
func (n *OldItemNames) Current(name string, data int32) (now string, byData bool) {
	low := strings.ToLower(name)
	if now, ok := n.Names[low]; ok {
		return now, false
	}
	split := n.ByData[low]
	if len(split) == 0 {
		return name, false
	}
	if data < 0 || int(data) >= len(split) {
		data = 0
	}
	return split[data], true
}
