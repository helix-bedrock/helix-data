package data_test

import (
	"testing"

	"github.com/helix-bedrock/helix-data/blockname"
	"github.com/helix-bedrock/helix-data/data"
	"github.com/helix-bedrock/helix-data/entityname"
	"github.com/helix-bedrock/helix-data/itemname"
)

func TestShownNames(t *testing.T) {
	names, err := data.AllShownNames()
	if err != nil {
		t.Fatal(err)
	}
	for item, want := range map[string]string{
		blockname.CoalBlock: "Block of Coal", itemname.Apple: "Apple", itemname.MusicDiscCat: "Music Disc",
		itemname.CoastArmorTrimSmithingTemplate: "Coast Armor Trim", "my:big_lamp": "Big Lamp", blockname.Bed: "White Bed",
	} {
		if got := names.Item(item); got != want {
			t.Errorf("%s: %q, want %q", item, got, want)
		}
	}
	for typ, want := range map[string]string{entityname.PolarBear: "Polar Bear", entityname.VillagerV2: "Villager"} {
		if got := names.Entity(typ); got != want {
			t.Errorf("%s: %q, want %q", typ, got, want)
		}
	}
	for aux, want := range map[int16]string{-1: "", 0: "Black Banner", 15: "White Banner", 16: ""} {
		if got, ok := names.ItemByAux(itemname.Banner, aux); got != want || ok != (want != "") {
			t.Errorf("banner %d: %q %v, want %q", aux, got, ok, want)
		}
	}
	if got, ok := names.ItemByAux(itemname.Apple, 0); ok {
		t.Errorf("an apple's aux value names it %q", got)
	}
}
