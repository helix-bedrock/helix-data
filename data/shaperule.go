package data

// ShapeRule names how BDS computes a block's shape in code. Blocks that share BDS's function share
// a rule.
type ShapeRule string

// Every shape rule a block follows.
const (
	// ShapeDoor is the shape of doors.
	ShapeDoor ShapeRule = "door"
	// ShapeSlab is the shape of slabs, single and double.
	ShapeSlab ShapeRule = "slab"
	// ShapeFence is the shape of fences.
	ShapeFence ShapeRule = "fence"
	// ShapeFenceGate is the shape of fence gates.
	ShapeFenceGate ShapeRule = "fence_gate"
	// ShapeHangingSign is the shape of hanging signs.
	ShapeHangingSign ShapeRule = "hanging_sign"
	// ShapeShelf is the shape of shelves.
	ShapeShelf ShapeRule = "shelf"
	// ShapeStairs is the shape of stairs.
	ShapeStairs ShapeRule = "stairs"
	// ShapeTrapdoor is the shape of trapdoors.
	ShapeTrapdoor ShapeRule = "trapdoor"
	// ShapeAmethyst is the shape of amethyst clusters and buds.
	ShapeAmethyst ShapeRule = "amethyst"
	// ShapeWall is the shape of walls.
	ShapeWall ShapeRule = "wall"
	// ShapeAnvil is the shape of anvils.
	ShapeAnvil ShapeRule = "anvil"
	// ShapeBamboo is the shape of the bamboo stalk.
	ShapeBamboo ShapeRule = "bamboo"
	// ShapeBell is the shape of the bell.
	ShapeBell ShapeRule = "bell"
	// ShapeBigDripleaf is the shape of the big dripleaf.
	ShapeBigDripleaf ShapeRule = "big_dripleaf"
	// ShapeCandle is the shape of candles.
	ShapeCandle ShapeRule = "candle"
	// ShapeCarpet is the shape of carpets.
	ShapeCarpet ShapeRule = "carpet"
	// ShapeShulkerBox is the shape of shulker boxes.
	ShapeShulkerBox ShapeRule = "shulker_box"
	// ShapePane is the shape of panes and bars.
	ShapePane ShapeRule = "pane"
	// ShapeBrewingStand is the shape of the brewing stand.
	ShapeBrewingStand ShapeRule = "brewing_stand"
	// ShapeCake is the shape of the cake.
	ShapeCake ShapeRule = "cake"
	// ShapeCauldron is the shape of the cauldron.
	ShapeCauldron ShapeRule = "cauldron"
	// ShapeChorusPlant is the shape of the chorus plant.
	ShapeChorusPlant ShapeRule = "chorus_plant"
	// ShapeCocoa is the shape of cocoa pods.
	ShapeCocoa ShapeRule = "cocoa"
	// ShapeComposter is the shape of the composter.
	ShapeComposter ShapeRule = "composter"
	// ShapeChain is the shape of chains.
	ShapeChain ShapeRule = "chain"
	// ShapeLantern is the shape of lanterns.
	ShapeLantern ShapeRule = "lantern"
	// ShapeSkull is the shape of heads and skulls.
	ShapeSkull ShapeRule = "skull"
	// ShapeEndGateway is the shape of the end gateway.
	ShapeEndGateway ShapeRule = "end_gateway"
	// ShapeEndPortalFrame is the shape of the end portal frame.
	ShapeEndPortalFrame ShapeRule = "end_portal_frame"
	// ShapeRod is the shape of end rods and lightning rods.
	ShapeRod ShapeRule = "rod"
	// ShapeGrindstone is the shape of the grindstone.
	ShapeGrindstone ShapeRule = "grindstone"
	// ShapeHopper is the shape of the hopper.
	ShapeHopper ShapeRule = "hopper"
	// ShapeDripstone is the shape of pointed dripstone, icicles and sulfur spikes.
	ShapeDripstone ShapeRule = "dripstone"
	// ShapeLadder is the shape of the ladder.
	ShapeLadder ShapeRule = "ladder"
	// ShapeMovingBlock is the shape of the block a piston moves.
	ShapeMovingBlock ShapeRule = "moving_block"
	// ShapePaleMossCarpet is the shape of the pale moss carpet.
	ShapePaleMossCarpet ShapeRule = "pale_moss_carpet"
	// ShapePistonArm is the shape of piston arms.
	ShapePistonArm ShapeRule = "piston_arm"
	// ShapePitcherCrop is the shape of the pitcher crop.
	ShapePitcherCrop ShapeRule = "pitcher_crop"
	// ShapePowderSnow is the shape of powder snow.
	ShapePowderSnow ShapeRule = "powder_snow"
	// ShapeScaffolding is the shape of scaffolding.
	ShapeScaffolding ShapeRule = "scaffolding"
	// ShapeSnowLayer is the shape of snow layers.
	ShapeSnowLayer ShapeRule = "snow_layer"
)
