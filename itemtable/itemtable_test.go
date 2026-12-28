package itemtable

import (
	"bytes"
	"testing"

	files "github.com/helix-bedrock/helix-data/data/files"
)

// TestRebuild checks that building items.json again from the tables it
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
		t.Fatal("rebuilt items.json differs from the embedded one")
	}
}

// TestItemList checks the item list comes back with its stack sizes, the
// default of 64 included, and leaves out the block-only entries.
func TestItemList(t *testing.T) {
	var items []struct {
		// Name is the item's identifier.
		Name string `json:"name"`
		// MaxStack is its stack size.
		MaxStack int `json:"maxStack"`
	}
	if err := Decode("items", &items); err != nil {
		t.Fatal(err)
	}
	if len(items) < 1600 {
		t.Fatalf("only %d items", len(items))
	}
	stack := map[string]int{}
	for _, it := range items {
		stack[it.Name] = it.MaxStack
	}
	if stack["minecraft:stone"] != 64 || stack["minecraft:diamond_sword"] != 1 || stack["minecraft:ender_pearl"] != 16 {
		t.Fatalf("stack sizes %d %d %d", stack["minecraft:stone"], stack["minecraft:diamond_sword"], stack["minecraft:ender_pearl"])
	}
	if _, ok := stack["minecraft:water"]; ok {
		t.Fatal("block-only entry minecraft:water listed as an item")
	}
}
