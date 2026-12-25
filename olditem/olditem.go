// Package olditem knows the items that go by another name than they once did. It needs nothing but
// the data files, so the world generator can use it as well as the engine.
package olditem

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/helix-bedrock/helix-data/data/files"
)

// file is the list of old names in the data files.
const file = "bds/old_item_names.json"

// Names are the item names from before they changed. Loot tables, trades and entity
// definitions still use them.
type Names struct {
	// Names are the current names by the old ones, both with their namespace, the old in lower case.
	Names map[string]string `json:"names"`
	// ByData are the old names that became one item per data value: the current names in data order.
	ByData map[string][]string `json:"by_data"`
}

// Read reads the old item names. Each call decodes a fresh copy.
func Read() (*Names, error) {
	raw, err := files.Files().ReadFile(file)
	if err != nil {
		return nil, fmt.Errorf("olditem: %w", err)
	}
	n := &Names{}
	if err := json.Unmarshal(raw, n); err != nil {
		return nil, fmt.Errorf("olditem: %w", err)
	}
	return n, nil
}

// Current is the name an item goes by now, for a name with its namespace in any case and its data
// value. byData says the data value chose the item and so means nothing more: a value past the
// list, or below 0 for none, chooses the first. A name that never changed comes back as it is.
func (n *Names) Current(name string, data int32) (now string, byData bool) {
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
