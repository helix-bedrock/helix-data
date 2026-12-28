package data_test

import (
	"slices"
	"testing"

	"github.com/helix-bedrock/helix-data/data"
)

// TestShapeRules checks that every computed block's rule has a constant.
func TestShapeRules(t *testing.T) {
	coll, err := data.CollisionData()
	if err != nil {
		t.Fatal(err)
	}
	known := []data.ShapeRule{
		data.ShapeDoor, data.ShapeSlab, data.ShapeFence, data.ShapeFenceGate, data.ShapeHangingSign,
		data.ShapeShelf, data.ShapeStairs, data.ShapeTrapdoor, data.ShapeAmethyst, data.ShapeWall,
		data.ShapeAnvil, data.ShapeBamboo, data.ShapeBell, data.ShapeBigDripleaf, data.ShapeCandle,
		data.ShapeCarpet, data.ShapeShulkerBox, data.ShapePane, data.ShapeBrewingStand, data.ShapeCake,
		data.ShapeCauldron, data.ShapeChorusPlant, data.ShapeCocoa, data.ShapeComposter, data.ShapeChain,
		data.ShapeLantern, data.ShapeSkull, data.ShapeEndGateway, data.ShapeEndPortalFrame, data.ShapeRod,
		data.ShapeGrindstone, data.ShapeHopper, data.ShapeDripstone, data.ShapeLadder, data.ShapeMovingBlock,
		data.ShapePaleMossCarpet, data.ShapePistonArm, data.ShapePitcherCrop, data.ShapePowderSnow, data.ShapeScaffolding,
		data.ShapeSnowLayer,
	}
	for name, c := range coll.Computed {
		if !slices.Contains(known, c.Rule) {
			t.Errorf("%s: rule %q has no constant", name, c.Rule)
		}
	}
}
