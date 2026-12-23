package data_test

import (
	"slices"
	"testing"

	"github.com/helix-bedrock/helix-data/commandenum"
	"github.com/helix-bedrock/helix-data/data"
	"github.com/helix-bedrock/helix-data/identifier"
)

// TestPOIBlocks checks that every block is a real one of one type only and that the names and
// groups are the ones /locate poi takes, the names in its order.
func TestPOIBlocks(t *testing.T) {
	types, err := data.ReadPOIBlocks()
	if err != nil {
		t.Fatal(err)
	}
	blocks, err := data.BlockMaterials()
	if err != nil {
		t.Fatal(err)
	}
	names := make([]string, 0, len(types))
	var tags []string
	seen := map[string]bool{}
	for _, p := range types {
		names = append(names, p.Name)
		if len(p.Blocks) == 0 {
			t.Errorf("%s has no blocks", p.Name)
		}
		for _, b := range p.Blocks {
			if _, ok := blocks[b]; seen[b] || !ok {
				t.Errorf("%s: %s is no block or listed twice", p.Name, b)
			}
			seen[b] = true
		}
		for _, tag := range p.Tags {
			if tag = identifier.TagPrefix + tag; !slices.Contains(tags, tag) {
				tags = append(tags, tag)
			}
		}
	}
	for enum, got := range map[data.CommandEnum][]string{commandenum.PoiType: names, commandenum.PoiTypeTag: tags} {
		want, err := enum.Values()
		if err != nil {
			t.Fatal(err)
		}
		if enum == commandenum.PoiTypeTag {
			slices.Sort(got)
			slices.Sort(want)
		}
		if !slices.Equal(got, want) {
			t.Errorf("%s: %q, want %q", enum, got, want)
		}
	}
}
