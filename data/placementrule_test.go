package data_test

import (
	"slices"
	"testing"

	"github.com/helix-bedrock/helix-data/data"
)

// TestPlacementRules checks that every rule and trait of the placement data has a constant.
func TestPlacementRules(t *testing.T) {
	placement, err := data.PlacementData()
	if err != nil {
		t.Fatal(err)
	}
	rules := []string{
		"", data.PlaceBell, data.PlaceCocoa, data.PlaceEndRod, data.PlaceFaceFacing, data.PlaceGlazedTerracotta, data.PlaceGrindstone, data.PlaceHopper, data.PlaceLadder, data.PlaceLantern, data.PlaceLeaves, data.PlaceLever, data.PlaceLookFacing, data.PlacePending, data.PlacePillar, data.PlacePiston, data.PlaceSkull, data.PlaceStairs, data.PlaceTorch, data.PlaceTrapdoor, data.PlaceTripwireHook, data.PlaceVault, data.PlaceVine, data.PlaceYawDirection, data.PlaceYawDirectionOffset,
	}
	traits := []string{data.TraitBlockFace, data.TraitCardinal, data.TraitFacing, data.TraitVerticalHalf}
	for block, p := range placement {
		if !slices.Contains(rules, p.Rule) {
			t.Errorf("%s: rule %q has no constant", block, p.Rule)
		}
		for _, trait := range p.Traits {
			if !slices.Contains(traits, trait.Kind) {
				t.Errorf("%s: trait %q has no constant", block, trait.Kind)
			}
		}
	}
}
