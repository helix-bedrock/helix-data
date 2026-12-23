package blockfamily_test

import (
	"testing"

	"github.com/helix-bedrock/helix-data/blockfamily"
	"github.com/helix-bedrock/helix-data/blockname"
)

func TestHas(t *testing.T) {
	for _, c := range []struct {
		family blockfamily.Family
		block  string
		want   bool
	}{
		{blockfamily.Button, blockname.StoneButton, true},
		{blockfamily.StandingSign, blockname.StandingSign, true},
		{blockfamily.StandingSign, blockname.WallSign, false},
		{blockfamily.WallSign, blockname.OakHangingSign, false},
		{blockfamily.CoralFan, blockname.DeadFireCoralWallFan, false},
		{blockfamily.Candle, blockname.RedCandleCake, false},
	} {
		if got := c.family.Has(c.block); got != c.want {
			t.Errorf("%s in %s: %v, want %v", c.block, c.family, got, c.want)
		}
	}
}
