package data

// DropKind is what a DropNode does; the fields a kind reads are named with it.
type DropKind string

// What a node drops.
const (
	// DropEmpty drops nothing.
	DropEmpty DropKind = "empty"
	// DropXPRange drops the block's experience, a number within its range.
	DropXPRange DropKind = "xp_range"
	// DropSelf drops the block itself, Count times.
	DropSelf DropKind = "self"
	// DropSelfStates drops the block itself with the states in States kept.
	DropSelfStates DropKind = "self_states"
	// DropItem drops the item Name, Count times.
	DropItem DropKind = "item"
	// DropExplosionDecay drops Of, each stack with a chance of 1 in the blast's radius.
	DropExplosionDecay DropKind = "explosion_decay"
	// DropNameTag drops Of with the name the block was given.
	DropNameTag DropKind = "name_tag"
	// DropCombine drops A and then B.
	DropCombine DropKind = "combine"
	// DropWhen drops Then if the test If passes, else Else.
	DropWhen DropKind = "when"
	// DropCrop drops a ripe crop: Product, Count times, and Seeds by chance.
	DropCrop DropKind = "crop"
	// DropItemNineMinusSix drops the item Name 0 to 2 times, mostly 0: a mushroom block's.
	DropItemNineMinusSix DropKind = "item_nine_minus_six"
	// DropPopcountMultiface drops the block once for each face the state State has a bit for.
	DropPopcountMultiface DropKind = "popcount_multiface"
	// DropStateHalfRounded drops the item Name for every two of the state State, at least once.
	DropStateHalfRounded DropKind = "state_half_rounded"
	// DropSnowHeight drops the block once per layer of the state State, a full one as the item Name.
	DropSnowHeight DropKind = "snow_height"
	// DropActorItem drops what the block entity makes of the item Name, or of the block.
	DropActorItem DropKind = "actor_item"
)

// What a node counts.
const (
	// DropConstant is the number N.
	DropConstant DropKind = "constant"
	// DropUniform is a number from Min to Max.
	DropUniform DropKind = "uniform"
	// DropFortuneMultiplier is Of times a number that grows with Fortune.
	DropFortuneMultiplier DropKind = "fortune_multiplier"
	// DropFortuneUniformBonus is Of and up to one more per level of Fortune.
	DropFortuneUniformBonus DropKind = "fortune_uniform_bonus"
	// DropLimit is Of, at most Max.
	DropLimit DropKind = "limit"
	// DropStatePlus is the state State and Add.
	DropStatePlus DropKind = "state_plus"
	// DropStemSeeds is a stem's seeds, more the older the state State says it is.
	DropStemSeeds DropKind = "stem_seeds"
)

// What a node asks.
const (
	// DropConfigToggle asks for a setting of the server.
	DropConfigToggle DropKind = "config_toggle"
	// DropSilkTouch asks for a tool with Silk Touch.
	DropSilkTouch DropKind = "silk_touch"
	// DropToolIs asks for the tool Name.
	DropToolIs DropKind = "tool_is"
	// DropToolHasTag asks for a tool with the tag Name.
	DropToolHasTag DropKind = "tool_has_tag"
	// DropOr asks whether A or B passes.
	DropOr DropKind = "or"
	// DropOneIn passes once in N times.
	DropOneIn DropKind = "one_in"
	// DropOneInByFortune passes once in as many times as Table has for the level of Fortune.
	DropOneInByFortune DropKind = "one_in_by_fortune"
	// DropChanceByFortune passes with the chance Table has for the level of Fortune.
	DropChanceByFortune DropKind = "chance_by_fortune"
	// DropNotExplosion asks that no blast broke the block.
	DropNotExplosion DropKind = "not_explosion"
	// DropStateIsBool asks whether the state State, true or false, is Value.
	DropStateIsBool DropKind = "state_is_bool"
	// DropStateIs asks whether the state State is Value.
	DropStateIs DropKind = "state_is"
	// DropStateAtLeast asks whether the state State is Value or more.
	DropStateAtLeast DropKind = "state_at_least"
)
