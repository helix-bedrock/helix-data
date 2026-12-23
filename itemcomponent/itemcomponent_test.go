package itemcomponent_test

import (
	"testing"

	"github.com/helix-bedrock/helix-data/data"
	"github.com/helix-bedrock/helix-data/itemcomponent"
)

// TestNames checks that the item list has every component and field named here.
func TestNames(t *testing.T) {
	items, err := data.ItemRegistry()
	if err != nil {
		t.Fatal(err)
	}
	fields := map[string][]string{
		itemcomponent.Properties:   {itemcomponent.UseDuration},
		itemcomponent.Durability:   {itemcomponent.MaxDurability},
		itemcomponent.Repairable:   {itemcomponent.RepairItems},
		itemcomponent.UseModifiers: {itemcomponent.StartUsing},
		itemcomponent.Food: {
			itemcomponent.Nutrition, itemcomponent.SaturationModifier, itemcomponent.CanAlwaysEat, itemcomponent.UsingConvertsTo,
			itemcomponent.RemoveEffects, itemcomponent.OnUseAction, itemcomponent.OnUseRange, itemcomponent.CooldownType,
			itemcomponent.CooldownTime, itemcomponent.Effects,
		},
	}
	for component, names := range fields {
		seen := map[string]bool{}
		for _, it := range items {
			have, _ := itemcomponent.Fields(it.Data, component)
			for name := range have {
				seen[name] = true
			}
		}
		for _, name := range names {
			if !seen[name] {
				t.Errorf("no item has %s with %s", component, name)
			}
		}
	}
}
