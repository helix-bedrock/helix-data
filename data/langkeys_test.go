package data_test

import (
	"slices"
	"testing"

	"github.com/helix-bedrock/helix-data/blockname"
	"github.com/helix-bedrock/helix-data/commandenum"
	"github.com/helix-bedrock/helix-data/commandname"
	"github.com/helix-bedrock/helix-data/commandword"
	"github.com/helix-bedrock/helix-data/data"
	"github.com/helix-bedrock/helix-data/messagekey"
)

func TestLangKeys(t *testing.T) {
	keys, err := data.LangKeys()
	if err != nil {
		t.Fatal(err)
	}
	for block, want := range map[string]string{
		blockname.OakLog: "tile.log.oak.name", blockname.Stone: "tile.stone.stone.name",
		blockname.DiamondOre: "tile.diamond_ore.name", "my:lamp": "tile.my:lamp.name",
	} {
		if got := keys.Of(block); got != want {
			t.Errorf("%s: %s, want %s", block, got, want)
		}
	}
}

func TestCommandEnums(t *testing.T) {
	for enum, one := range map[data.CommandEnum]string{
		data.EnumDamageCauses: "entity_attack", data.EnumInputPermissions: "lateral_movement", data.EnumStructures: "minecraft:end_city",
		data.EnumFeatures: "minecraft:oak_tree_feature", data.EnumFeatureRules: "minecraft:birch_forest_before_surface_wildflowers_feature_rules",
	} {
		got, err := enum.Values()
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Contains(got, one) {
			t.Errorf("%s: no %s in %d values", enum, one, len(got))
		}
	}
	if _, err := data.CommandEnum("Block").Values(); err == nil {
		t.Error("Block, which the engine fills, has values")
	}
}

func TestCommandList(t *testing.T) {
	list, err := data.CommandList()
	if err != nil {
		t.Fatal(err)
	}
	tp := list[commandname.Teleport]
	if tp.Description != messagekey.CommandsTpDescription || tp.WithoutCheats() || !slices.Equal(tp.OtherNames(), []string{"tp"}) {
		t.Errorf("teleport: %+v", tp)
	}
	if me := list[commandname.Me]; !me.WithoutCheats() || me.Permission != 0 || me.OtherNames() != nil {
		t.Errorf("me: %+v", me)
	}
	enums, err := data.CommandEnums()
	if err != nil {
		t.Fatal(err)
	}
	set := list[commandname.Time].FixedWords(enums)[commandword.Set]
	if want := (data.CommandArgument{Name: "mode", Enum: commandenum.TimeModeSet}); set != want {
		t.Errorf("/time set: %+v, want %+v", set, want)
	}
	if as, ok := list[commandname.Execute].FixedWords(enums)[commandword.As]; ok {
		t.Errorf("as of /execute stands for two arguments, got %+v", as)
	}
}

// TestCommandNameLists checks that old names are left out of suggestions and new ones are not, that
// things no command makes are named, and which arguments are shown by their words.
func TestCommandNameLists(t *testing.T) {
	lists, err := data.CommandNameLists()
	if err != nil {
		t.Fatal(err)
	}
	for _, enum := range []data.CommandEnum{commandenum.Block, commandenum.Item} {
		if words := lists[enum].Unlisted; !slices.Contains(words, "planks") || slices.Contains(words, "oak_planks") {
			t.Errorf("%s: %v", enum, words)
		}
	}
	if words := lists[commandenum.EntityType].Withheld; !slices.Contains(words, "minecraft:player") || slices.Contains(words, "minecraft:cow") {
		t.Errorf("entity types: %v", words)
	}
	list, err := data.CommandList()
	if err != nil {
		t.Fatal(err)
	}
	if a := list[commandname.Weather].Overloads[0].Arguments[0]; !a.ShownByWords() {
		t.Errorf("/weather's first argument: %+v", a)
	}
	if a := list[commandname.Give].Overloads[0].Arguments[1]; a.ShownByWords() {
		t.Errorf("/give's second argument: %+v", a)
	}
}
