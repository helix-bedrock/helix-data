package data_test

import (
	"testing"

	"github.com/helix-bedrock/helix-data/data"
	"github.com/helix-bedrock/helix-data/itemname"
)

// TestOldItemNames checks that every old name leads to an item there is, and what a data value chooses.
func TestOldItemNames(t *testing.T) {
	old, err := data.ReadOldItemNames()
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		name   string
		data   int32
		want   string
		byData bool
	}{
		{"minecraft:clownFish", 3, itemname.TropicalFish, false},
		{"minecraft:dye", 4, itemname.LapisLazuli, true},
		{"minecraft:dye", -1, itemname.InkSac, true},
		{"minecraft:dye", 99, itemname.InkSac, true},
		{itemname.Stick, 0, itemname.Stick, false},
	} {
		if got, byData := old.Current(c.name, c.data); got != c.want || byData != c.byData {
			t.Errorf("%s with data %d: %s %v, want %s %v", c.name, c.data, got, byData, c.want, c.byData)
		}
	}
}

// TestParticleTypes checks numbers seen on the wire on both sides of the types without a name.
func TestParticleTypes(t *testing.T) {
	types, err := data.ParticleTypes()
	if err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]int32{"none": 0, "portal": 23, "watersplash": 25, "mobspellambient": 35, "dragonbreath": 49, "wolfarmorcrack": 92, "pausemobgrowth": 99, "resetmobgrowth": 100} {
		if got, ok := types[name]; !ok || got != want {
			t.Errorf("%s is %d (%v), want %d", name, got, ok, want)
		}
	}
	if _, ok := types[""]; ok {
		t.Error("a type without a name has one")
	}
}
