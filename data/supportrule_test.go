package data_test

import (
	"slices"
	"testing"

	"github.com/helix-bedrock/helix-data/data"
)

// TestSupportRules checks that every block's support rule has a constant.
func TestSupportRules(t *testing.T) {
	support, err := data.SupportData()
	if err != nil {
		t.Fatal(err)
	}
	known := []data.SupportRule{
		data.SupportAll, data.SupportTop, data.SupportBottom, data.SupportEnds, data.SupportNotTop,
		data.SupportStairs, data.SupportSlab, data.SupportTrapdoor, data.SupportShelf, data.SupportChain,
		data.SupportRod, data.SupportSkull, data.SupportPistonArm, data.SupportSnow, data.SupportGrindstone,
	}
	for name, rule := range support.Rules {
		if !slices.Contains(known, rule) {
			t.Errorf("%s: rule %q has no constant", name, rule)
		}
	}
}
