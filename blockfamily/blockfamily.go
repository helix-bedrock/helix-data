// Package blockfamily names the groups of vanilla blocks that only their name tells apart, such as
// every button: vanilla names all of a group's blocks with the same ending. It imports only strings,
// so every Helix library can use it.
package blockfamily

import "strings"

// Family is the end every name of a group of blocks has, and no other vanilla block's.
type Family string

// The families.
const (
	// StandingSign is the signs that stand on a block.
	StandingSign Family = "standing_sign"
	// WallSign is the signs on a wall.
	WallSign Family = "wall_sign"
	// HangingSign is the hanging signs.
	HangingSign Family = "_hanging_sign"
	// Banner is the banners, standing and on a wall.
	Banner Family = "banner"
	// Button is the buttons.
	Button Family = "_button"
	// PressurePlate is the pressure plates, weighted ones too.
	PressurePlate Family = "_pressure_plate"
	// Coral is the coral plants, live and dead, without the fans and the blocks of coral.
	Coral Family = "_coral"
	// CoralWallFan is the coral fans on a wall, live and dead.
	CoralWallFan Family = "_coral_wall_fan"
	// CoralFan is the coral fans on the ground, live and dead.
	CoralFan Family = "_coral_fan"
	// Sapling is the saplings, the bamboo one too.
	Sapling Family = "_sapling"
	// Slab is the slabs, single and double: data.BlockPropertyHalfSlab tells the two apart.
	Slab Family = "_slab"
	// Fence is the fences.
	Fence Family = "_fence"
	// Wall is the walls.
	Wall Family = "_wall"
	// GlassPane is the glass panes, clear and stained.
	GlassPane Family = "glass_pane"
	// StainedGlass is the blocks of stained glass.
	StainedGlass Family = "_stained_glass"
	// StainedGlassPane is the stained glass panes.
	StainedGlassPane Family = "_stained_glass_pane"
	// Bars is the bars of iron and copper.
	Bars Family = "_bars"
	// Shelf is the shelves (not bookshelves).
	Shelf Family = "_shelf"
	// ShulkerBox is the shulker boxes.
	ShulkerBox Family = "_shulker_box"
	// CopperChest is the copper chests of every age, waxed or not.
	CopperChest Family = "copper_chest"
	// CopperBulb is the copper bulbs of every age, waxed or not.
	CopperBulb Family = "copper_bulb"
	// CopperGolemStatue is the copper golem statues of every age, waxed or not.
	CopperGolemStatue Family = "copper_golem_statue"
	// LightningRod is the lightning rods of every age, waxed or not.
	LightningRod Family = "lightning_rod"
	// Candle is the candles, without the cakes that hold one.
	Candle Family = "candle"
	// CandleCake is the cakes with a candle.
	CandleCake Family = "candle_cake"
	// ConcretePowder is the concrete powder.
	ConcretePowder Family = "_concrete_powder"
	// Terracotta is the dyed terracotta, plain and glazed: GlazedTerracotta tells the two apart.
	Terracotta Family = "_terracotta"
	// GlazedTerracotta is the glazed terracotta.
	GlazedTerracotta Family = "_glazed_terracotta"
	// Leaves is the leaves.
	Leaves Family = "_leaves"
	// Log is the overworld's logs, stripped or not.
	Log Family = "_log"
	// Wood is the overworld's wood blocks, bark on every side, stripped or not.
	Wood Family = "_wood"
	// Carpet is the carpets, the moss ones too.
	Carpet Family = "carpet"
)

// Has reports whether the named block is one of the family.
func (f Family) Has(block string) bool { return strings.HasSuffix(block, string(f)) }
