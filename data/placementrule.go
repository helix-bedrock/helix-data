package data

// The rules of Placement.Rule.
const (
	// PlaceBell is the rule of a bell: between two blocks it takes hold of both.
	PlaceBell = "bell"
	// PlaceCocoa is the rule of cocoa, facing the log it hangs on.
	PlaceCocoa = "cocoa"
	// PlaceEndRod is the rule of an end rod, turned round when put on another one.
	PlaceEndRod = "end_rod"
	// PlaceFaceFacing is the rule of blocks that face the side clicked.
	PlaceFaceFacing = "face_facing"
	// PlaceGlazedTerracotta is the rule of glazed terracotta, facing the player.
	PlaceGlazedTerracotta = "glazed_terracotta"
	// PlaceGrindstone is the rule of a grindstone, held by the clicked block alone.
	PlaceGrindstone = "grindstone"
	// PlaceHopper is the rule of a hopper, its spout into the clicked block.
	PlaceHopper = "hopper"
	// PlaceLadder is the rule of a ladder, on the side clicked.
	PlaceLadder = "ladder"
	// PlaceLantern is the rule of lanterns, which stand or hang.
	PlaceLantern = "lantern"
	// PlaceLeaves is the rule of leaves, which do not decay once placed.
	PlaceLeaves = "leaves"
	// PlaceLever is the rule of a lever.
	PlaceLever = "lever"
	// PlaceLookFacing is the rule of blocks that face the way the player looks, up and down too.
	PlaceLookFacing = "look_facing"
	// PlacePending is the rule of blocks whose rule needs more of the world than this data tells.
	PlacePending = "pending"
	// PlacePillar is the rule of logs and pillars, along the side clicked.
	PlacePillar = "pillar"
	// PlacePiston is the rule of pistons, facing the player, up and down too.
	PlacePiston = "piston"
	// PlaceSkull is the rule of heads, standing or on a wall.
	PlaceSkull = "skull"
	// PlaceStairs is the rule of stairs: facing and upside down.
	PlaceStairs = "stairs"
	// PlaceTorch is the rule of torches, standing or on a wall.
	PlaceTorch = "torch"
	// PlaceTrapdoor is the rule of trapdoors.
	PlaceTrapdoor = "trapdoor"
	// PlaceTripwireHook is the rule of a tripwire hook, on the side clicked.
	PlaceTripwireHook = "tripwire_hook"
	// PlaceVault is the rule of a vault, facing the player.
	PlaceVault = "vault"
	// PlaceVine is the rule of vines, on the side clicked.
	PlaceVine = "vine"
	// PlaceYawDirection is the rule of blocks that turn with the player.
	PlaceYawDirection = "yaw_direction"
	// PlaceYawDirectionOffset is the rule of blocks that turn with the player, a fixed turn on.
	PlaceYawDirectionOffset = "yaw_direction_offset"
)

// The kinds of PlacementTrait.
const (
	// TraitBlockFace sets the side clicked.
	TraitBlockFace = "block_face"
	// TraitCardinal sets the way the player looks, turned by Offset degrees.
	TraitCardinal = "cardinal"
	// TraitFacing sets the way the player looks, up and down too.
	TraitFacing = "facing"
	// TraitVerticalHalf sets the upper or lower half clicked.
	TraitVerticalHalf = "vertical_half"
)
