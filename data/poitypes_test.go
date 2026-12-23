package data_test

import (
	"strings"
	"testing"

	"github.com/helix-bedrock/helix-data/data"
	"github.com/helix-bedrock/helix-data/entityname"
)

// TestPOITypes checks that every block is a real one of one kind only, that the events are the
// villager's own and that no kind lacks a number it needs.
func TestPOITypes(t *testing.T) {
	list, err := data.ReadPOITypes()
	if err != nil {
		t.Fatal(err)
	}
	entities, err := data.Entities()
	if err != nil {
		t.Fatal(err)
	}
	blocks, err := data.BlockMaterials()
	if err != nil {
		t.Fatal(err)
	}
	villager := string(entities[entityname.VillagerV2])
	seen, kinds := map[string]bool{}, map[string]int{}
	for _, p := range list {
		kinds[p.Kind]++
		if p.Name == "" || p.Capacity <= 0 || p.Weight <= 0 || p.Radius <= 0 || (p.InitEvent == "") != (p.EndEvent == "") {
			t.Errorf("something is missing: %+v", p)
		}
		for _, b := range p.Blocks {
			if _, ok := blocks[b]; seen[b] || !ok {
				t.Errorf("%s: %s is no block or listed twice", p.Name, b)
			}
			seen[b] = true
		}
		for _, e := range []string{p.InitEvent, p.EndEvent} {
			if !strings.Contains(villager, `"`+e+`"`) && e != "" {
				t.Errorf("%s: villagers have no event %q", p.Name, e)
			}
		}
	}
	if len(kinds) != 3 || kinds[data.POIBed] != 1 || kinds[data.POIMeeting] != 1 || kinds[data.POIJob] == 0 {
		t.Errorf("kinds: %v", kinds)
	}
}
