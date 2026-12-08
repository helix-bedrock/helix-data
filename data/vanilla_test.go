package data

import (
	"encoding/json"
	"io/fs"
	"slices"
	"testing"
)

func TestBlockStates(t *testing.T) {
	states, err := BlockStates()
	if err != nil {
		t.Fatal(err)
	}
	// The count the README records for 1.26.60.
	if len(states) != 25047 {
		t.Fatalf("got %d states, want 25047", len(states))
	}
	found := false
	for _, s := range states {
		if s.Name == "minecraft:air" {
			found = true
		}
	}
	if !found {
		t.Fatal("no minecraft:air")
	}
}

func TestItems(t *testing.T) {
	items, err := Items()
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1652 {
		t.Fatalf("got %d items, want 1652", len(items))
	}
	want := map[string]int{"minecraft:stone": 64, "minecraft:ender_pearl": 16, "minecraft:diamond_sword": 1}
	for _, it := range items {
		if n, ok := want[it.Name]; ok && it.MaxStack != n {
			t.Errorf("%s: max stack %d, want %d", it.Name, it.MaxStack, n)
		}
	}
}

func TestEntities(t *testing.T) {
	ents, err := Entities()
	if err != nil {
		t.Fatal(err)
	}
	if len(ents) != 131 {
		t.Fatalf("got %d entities, want 131", len(ents))
	}
	for _, id := range []string{"minecraft:zombie", "minecraft:cow", "minecraft:player"} {
		if _, ok := ents[id]; !ok {
			t.Errorf("no %s", id)
		}
	}
	loot, err := EntityLoot()
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := loot["loot_tables/entities/zombie.json"]; !ok {
		t.Error("no zombie loot table")
	}
}

func TestSpawnRules(t *testing.T) {
	rules, err := SpawnRules()
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"minecraft:zombie", "minecraft:cow"} {
		if _, ok := rules[id]; !ok {
			t.Errorf("no spawn rule for %s", id)
		}
	}
}

func TestFiles(t *testing.T) {
	f := Files()
	for _, p := range []string{"vanilla/biomes/plains.biome.json", "vanilla/trading/librarian_trades.json", "bds/villages.json"} {
		b, err := f.ReadFile(p)
		if err != nil || len(b) == 0 {
			t.Errorf("%s: %d bytes, %v", p, len(b), err)
		}
	}
	n := 0
	if err := fs.WalkDir(f, "vanilla", func(_ string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			n++
		}
		return err
	}); err != nil {
		t.Fatal(err)
	}
	// The count cmd/vanilla printed for 1.26.60.6.
	if n != 4410 {
		t.Errorf("got %d vanilla files, want 4410", n)
	}
	if _, err := f.Open("../vanilla.go"); err == nil {
		t.Error("opened a path outside the tree")
	}
}

func TestFilesSpawnRules(t *testing.T) {
	b, err := fs.ReadFile(Files(), "spawn_rules.json")
	if err != nil {
		t.Fatal(err)
	}
	if len(b) == 0 {
		t.Fatal("empty spawn_rules.json")
	}
}

func TestFilesBlockMaterials(t *testing.T) {
	b, err := fs.ReadFile(Files(), "bds/block_materials.json")
	if err != nil {
		t.Fatal(err)
	}
	var m struct {
		Materials []struct {
			Type int `json:"type"`
		} `json:"materials"`
		Blocks map[string]int `json:"blocks"`
	}
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	if len(m.Blocks) < 1400 || len(m.Materials) == 0 {
		t.Fatalf("%d blocks, %d materials", len(m.Blocks), len(m.Materials))
	}
	if m.Blocks["minecraft:water"] != 5 || m.Blocks["minecraft:air"] != 0 {
		t.Fatalf("water %d, air %d", m.Blocks["minecraft:water"], m.Blocks["minecraft:air"])
	}
}

// TestBlockProperties checks that every block state has properties and
// that per-state arrays match the block's state count.
func TestBlockProperties(t *testing.T) {
	props, err := AllBlockProperties()
	if err != nil {
		t.Fatal(err)
	}
	states, err := BlockStates()
	if err != nil {
		t.Fatal(err)
	}
	count := map[string]int{}
	for _, s := range states {
		count[s.Name]++
	}
	if len(props) != len(count) {
		t.Fatalf("%d blocks with properties, %d blocks with states", len(props), len(count))
	}
	for name, n := range count {
		p, ok := props[name]
		if !ok {
			t.Fatalf("%s has no properties", name)
		}
		if l := len(p.LightEmission); l != 1 && l != n {
			t.Fatalf("%s: %d light emission values for %d states", name, l, n)
		}
	}
	if got := props["minecraft:stone"].LightDampening.At(0); got != 15 {
		t.Fatalf("stone light dampening %d, want 15", got)
	}
}

// TestItemRegistry checks BDS's item list against items.json.
func TestItemRegistry(t *testing.T) {
	reg, err := ItemRegistry()
	if err != nil {
		t.Fatal(err)
	}
	list, err := Items()
	if err != nil {
		t.Fatal(err)
	}
	ids := map[int16]string{}
	names := map[string]bool{}
	for _, it := range reg {
		if other, dup := ids[it.RuntimeID]; dup {
			t.Fatalf("%s and %s share ID %d", it.Name, other, it.RuntimeID)
		}
		ids[it.RuntimeID] = it.Name
		names[it.Name] = true
	}
	missing := 0
	for _, it := range list {
		if !names[it.Name] {
			missing++
		}
	}
	t.Logf("%d items in the registry, %d in items.json, %d of those not in the registry", len(reg), len(list), missing)
}

// TestJoinPackets checks the other join packets decode and agree with the
// item registry and biome IDs.
func TestJoinPackets(t *testing.T) {
	ids, err := BiomeIDs()
	if err != nil {
		t.Fatal(err)
	}
	defs, err := BiomeDefinitions()
	if err != nil {
		t.Fatal(err)
	}
	for _, b := range defs.BiomeDefinitions {
		if _, ok := ids[defs.StringList[b.NameIndex]]; !ok {
			t.Fatalf("biome %s has no ID", defs.StringList[b.NameIndex])
		}
	}
	// The join packets are still the 1.26.60 capture (a 1.26.70 capture needs
	// a client join), so ice_caves, vanilla since 1.26.70, has an ID but no
	// definition yet. Remove it from pending once the packets are recaptured.
	pending := map[string]bool{"minecraft:ice_caves": true}
	defined := make(map[string]bool, len(defs.BiomeDefinitions))
	for _, b := range defs.BiomeDefinitions {
		defined[defs.StringList[b.NameIndex]] = true
	}
	for name := range ids {
		if !defined[name] && !pending[name] {
			t.Errorf("biome %s has an ID but no definition", name)
		}
	}
	if _, err := ActorIdentifiers(); err != nil {
		t.Fatal(err)
	}
	if _, err := CreativeContent(); err != nil {
		t.Fatal(err)
	}
	if _, err := CraftingData(); err != nil {
		t.Fatal(err)
	}
	blocks, err := BlockDefinitions()
	if err != nil {
		t.Fatal(err)
	}
	if len(blocks) != 98 {
		t.Fatalf("%d block definitions, want BDS's 98", len(blocks))
	}
	if _, err := VoxelShapes(); err != nil {
		t.Fatal(err)
	}
	if _, err := JigsawStructureData(); err != nil {
		t.Fatal(err)
	}
}

func TestMiningData(t *testing.T) {
	m, err := MiningData()
	if err != nil {
		t.Fatal(err)
	}
	if p := m.Items["minecraft:iron_pickaxe"]; p.Rule != "digger" || p.Tier != 2 || p.Speed != 6 || p.Tag != "minecraft:is_pickaxe_item_destructible" {
		t.Errorf("iron pickaxe %+v", p)
	}
	if b := m.Blocks["minecraft:obsidian"]; !b.NeedsTool || len(b.Tags) == 0 {
		t.Errorf("obsidian %+v", b)
	}
	if len(m.Blocks) != 1507 || len(m.TierTags) != 4 {
		t.Errorf("%d blocks, %d tier tags", len(m.Blocks), len(m.TierTags))
	}
}

// TestBreakPlace checks a few known values of BDS 1.26.60's break and
// place table.
func TestBreakPlace(t *testing.T) {
	b, err := BreakPlaceData()
	if err != nil {
		t.Fatal(err)
	}
	if d := b.Items["minecraft:iron_pickaxe"]; d.MaxDamage != 250 || d.Rule != "digger" {
		t.Errorf("iron pickaxe: %+v", d)
	}
	if d := b.Items["minecraft:shears"]; d.MaxDamage != 238 || d.Rule != "shears" {
		t.Errorf("shears: %+v", d)
	}
	if !slices.Contains(b.Replaceable, "minecraft:water") || slices.Contains(b.Replaceable, "minecraft:stone") {
		t.Error("replaceable list is wrong")
	}
}

func TestCollisionData(t *testing.T) {
	c, err := CollisionData()
	if err != nil {
		t.Fatal(err)
	}
	if b := c.Blocks["minecraft:stone"]; len(b.Boxes) != 1 || b.Boxes[0] != (Box{0, 0, 0, 1, 1, 1}) {
		t.Fatalf("stone: %+v", b)
	}
	if len(c.Blocks["minecraft:shelf_mushroom"].States) == 0 || c.Computed["minecraft:oak_stairs"].Rule != "stairs" {
		t.Fatal("per-state or computed entries missing")
	}
}

func TestBlockFacts(t *testing.T) {
	c, err := Climbable()
	if err != nil || !slices.Contains(c, "minecraft:ladder") || slices.Contains(c, "minecraft:stone") {
		t.Fatalf("climbable %v, %v", c, err)
	}
	pl, err := PlacementData()
	if err != nil || pl["minecraft:oak_stairs"].Rule != "stairs" || len(pl["minecraft:furnace"].Traits) != 1 {
		t.Fatalf("placement: stairs %+v, furnace %+v, %v", pl["minecraft:oak_stairs"], pl["minecraft:furnace"], err)
	}
	m, err := BlockMaterials()
	if err != nil || m["minecraft:water"] != MaterialWater {
		t.Fatalf("materials: water %d, %v", m["minecraft:water"], err)
	}
	l, err := Liquids()
	if err != nil || !slices.Contains(l.Reaction["blocking"], "minecraft:stone") || !slices.Contains(l.CanContain, "minecraft:oak_stairs") {
		t.Fatalf("liquids: %v", err)
	}
}

func TestBlockDrops(t *testing.T) {
	drops, err := BlockDrops()
	if err != nil {
		t.Fatal(err)
	}
	stone, ok := drops["minecraft:stone"]
	if !ok || stone.Drops == nil || stone.Drops.Else == nil || stone.Drops.Else.Of.Name != "minecraft:cobblestone" {
		t.Errorf("stone drops %+v", stone)
	}
	if drops["minecraft:diamond_ore"].XP != [2]int32{3, 7} {
		t.Errorf("diamond ore xp %v", drops["minecraft:diamond_ore"].XP)
	}
}
