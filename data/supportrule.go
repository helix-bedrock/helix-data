package data

// SupportRule names which faces of a block hold what is attached to it. A block without a rule
// holds nothing.
type SupportRule string

// Every support rule a block follows.
const (
	// SupportNone is no rule: no face holds anything.
	SupportNone SupportRule = ""
	// SupportAll holds on every face.
	SupportAll SupportRule = "all"
	// SupportTop holds on the top.
	SupportTop SupportRule = "top"
	// SupportBottom holds on the underside.
	SupportBottom SupportRule = "bottom"
	// SupportEnds holds on the top and the underside.
	SupportEnds SupportRule = "ends"
	// SupportNotTop holds on every face but the top.
	SupportNotTop SupportRule = "not_top"
	// SupportStairs holds on the full faces of stairs.
	SupportStairs SupportRule = "stairs"
	// SupportSlab holds on the outer face of a slab's half.
	SupportSlab SupportRule = "slab"
	// SupportTrapdoor holds on the flat side of a trapdoor.
	SupportTrapdoor SupportRule = "trapdoor"
	// SupportShelf holds on the back of a shelf.
	SupportShelf SupportRule = "shelf"
	// SupportChain holds on the ends of a chain that hangs upright.
	SupportChain SupportRule = "chain"
	// SupportRod holds on the ends of a rod that stands or hangs.
	SupportRod SupportRule = "rod"
	// SupportSkull holds on the underside of a head on a floor.
	SupportSkull SupportRule = "skull"
	// SupportPistonArm holds on the face of a piston's plate.
	SupportPistonArm SupportRule = "piston_arm"
	// SupportSnow holds on every face of a full block of snow layers.
	SupportSnow SupportRule = "snow"
	// SupportGrindstone holds on the side a grindstone is mounted by.
	SupportGrindstone SupportRule = "grindstone"
)
