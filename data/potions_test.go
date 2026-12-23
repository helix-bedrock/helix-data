package data_test

import (
	"io/fs"
	"path"
	"strings"
	"testing"

	"github.com/helix-bedrock/helix-data/data"
	"github.com/helix-bedrock/helix-data/data/files"
)

// TestPotions checks that every potion the brewing recipes name is in the list, once.
func TestPotions(t *testing.T) {
	list, err := data.ReadPotions()
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, p := range list {
		if seen[p.Name] {
			t.Errorf("%s is there twice", p.Name)
		}
		seen[p.Name] = true
		for _, e := range p.Effects {
			if e.Ticks <= 0 || e.Amplifier < 0 {
				t.Errorf("%s: %+v", p.Name, e)
			}
		}
	}
	const recipes, prefix = "vanilla/recipes", "minecraft:potion_type:"
	recipeFiles, err := fs.ReadDir(files.Files(), recipes)
	if err != nil {
		t.Fatal(err)
	}
	named := 0
	for _, f := range recipeFiles {
		text, err := fs.ReadFile(files.Files(), path.Join(recipes, f.Name()))
		if err != nil {
			t.Fatal(err)
		}
		for _, part := range strings.Split(string(text), prefix)[1:] {
			name, _, _ := strings.Cut(part, `"`)
			if named++; !seen[strings.ToLower(name)] {
				t.Errorf("%s names potion %q, which is not in the list", f.Name(), name)
			}
		}
	}
	if named == 0 {
		t.Error("no recipe names a potion")
	}
}

// TestPaintingMotives checks that the motives are there once each, whole blocks in size.
func TestPaintingMotives(t *testing.T) {
	list, err := data.ReadPaintingMotives()
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, m := range list {
		if seen[m.Name] || m.Width <= 0 || m.Height <= 0 || m.Width%16 != 0 || m.Height%16 != 0 {
			t.Errorf("wrong or twice: %+v", m)
		}
		seen[m.Name] = true
	}
	if len(list) == 0 || !list[0].Placeable {
		t.Error("the first motive, shown for unknown ones, is no placeable one")
	}
}
