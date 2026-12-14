package blocktable

import (
	"bytes"
	"testing"

	files "github.com/helix-bedrock/helix-data/data/files"
)

// TestRebuild checks that building blocks.json again from the tables it
// gives back writes the same file, byte for byte: no table loses or
// changes a value on the way, and the format is stable.
func TestRebuild(t *testing.T) {
	raw, err := files.Files().ReadFile(File)
	if err != nil {
		t.Fatal(err)
	}
	tb, err := Load(raw)
	if err != nil {
		t.Fatal(err)
	}
	docs := map[string][]byte{}
	for _, n := range Tables() {
		if docs[n], err = tb.Doc(n); err != nil {
			t.Fatal(err)
		}
	}
	out, err := Build(docs)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(out, raw) {
		t.Fatal("rebuilt blocks.json differs from the embedded one")
	}
}

// TestEveryBlockHasDefaultState checks that every block in blocks.json has
// a default state, so no table names a block BDS does not register.
func TestEveryBlockHasDefaultState(t *testing.T) {
	tb, err := Embedded()
	if err != nil {
		t.Fatal(err)
	}
	var def map[string]map[string]any
	if err := tb.Decode("block_defaults", &def); err != nil {
		t.Fatal(err)
	}
	names := tb.Blocks()
	if len(names) < 1400 {
		t.Fatalf("only %d blocks", len(names))
	}
	for _, n := range names {
		if _, ok := def[n]; !ok {
			t.Errorf("%s has no default state", n)
		}
	}
}

// TestAccessors checks the typed accessors read their tables.
func TestAccessors(t *testing.T) {
	rules, err := SupportRules()
	if err != nil || rules["minecraft:stone"] != "all" {
		t.Fatalf("support of stone %q, %v", rules["minecraft:stone"], err)
	}
	solid, err := SolidBlocks()
	if err != nil || len(solid) == 0 {
		t.Fatalf("%d solid blocks, %v", len(solid), err)
	}
	flags, err := AllTypeFlags()
	if err != nil || flags["minecraft:stone"].Properties == 0 {
		t.Fatalf("stone flags %+v, %v", flags["minecraft:stone"], err)
	}
	holders, err := LiquidHolders()
	if err != nil || len(holders) == 0 {
		t.Fatalf("%d liquid holders, %v", len(holders), err)
	}
}

// TestBuildRejectsUnsorted checks that Build refuses a list it could not
// give back in the same order.
func TestBuildRejectsUnsorted(t *testing.T) {
	b := &builder{fields: map[string]map[string]string{}, states: map[string]map[string]string{}}
	if err := b.addList("solid", []any{"minecraft:b", "minecraft:a"}, "true"); err == nil {
		t.Fatal("unsorted list accepted")
	}
}
