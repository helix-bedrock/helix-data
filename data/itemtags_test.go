package data_test

import (
	"testing"

	"github.com/helix-bedrock/helix-data/data"
)

// TestItemTags checks that the item tags read and that every item they name exists.
func TestItemTags(t *testing.T) {
	tags, err := data.ReadItemTags()
	if err != nil {
		t.Fatal(err)
	}
	if tags.Version != data.Version || len(tags.Made) == 0 {
		t.Fatalf("version %q, %d tags", tags.Version, len(tags.Made))
	}
	items, err := data.Items()
	if err != nil {
		t.Fatal(err)
	}
	known := map[string]bool{}
	for _, it := range items {
		known[it.Name] = true
	}
	for name := range tags.Made {
		if !known[name] {
			t.Errorf("made tag of %s, which is no item", name)
		}
	}
	for _, name := range tags.Loaded {
		if tags.Made[name] == nil {
			t.Errorf("%s gets a tag on load but has no made tag", name)
		}
	}
}
