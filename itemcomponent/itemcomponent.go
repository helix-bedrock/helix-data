// Package itemcomponent names the components of items as the item list sends them to clients, and
// their fields, and finds one in an item's data. It imports nothing, so every package can use it.
package itemcomponent

// The parts of an item's data that hold components.
const (
	// Components holds the components by name (TAG_Compound).
	Components = "components"
	// Properties is the component with the item's plain properties, such as UseDuration.
	Properties = "item_properties"
)

// The components, by their identifier.
const (
	// Food is what eating the item does.
	Food = "minecraft:food"
	// UseDurationComponent is how long using the item takes, in ticks, the number itself.
	UseDurationComponent = "minecraft:use_duration"
	// UseModifiers is how using the item is limited and what it does to the player's speed.
	UseModifiers = "minecraft:use_modifiers"
	// Repairable says what repairs the item.
	Repairable = "minecraft:repairable"
	// Durability is how much the item can take.
	Durability = "minecraft:durability"
)

// Fields of Properties and Durability.
const (
	// UseDuration is how long using the item takes, in ticks.
	UseDuration = "use_duration"
	// MaxDurability is how much damage the item can take.
	MaxDurability = "max_durability"
)

// Fields of Food.
const (
	// Nutrition is how much hunger it fills.
	Nutrition = "nutrition"
	// SaturationModifier is the saturation it gives for each point of Nutrition.
	SaturationModifier = "saturation_modifier"
	// CanAlwaysEat says it can be eaten when not hungry.
	CanAlwaysEat = "can_always_eat"
	// UsingConvertsTo is the item left over, without the minecraft: namespace.
	UsingConvertsTo = "using_converts_to"
	// RemoveEffects are the numbers of the effects it takes away.
	RemoveEffects = "remove_effects"
	// OnUseAction is what else eating it does, a name or a number.
	OnUseAction = "on_use_action"
	// OnUseRange is how far OnUseAction reaches on each axis.
	OnUseRange = "on_use_range"
	// CooldownType is the group of items its cooldown holds back.
	CooldownType = "cooldown_type"
	// CooldownTime is how long the cooldown lasts, in ticks.
	CooldownTime = "cooldown_time"
	// Effects are the effects it gives, each with EffectID, EffectAmplifier, EffectDuration and
	// EffectChance.
	Effects = "effects"
	// EffectID is the number of an effect.
	EffectID = "id"
	// EffectAmplifier is an effect's level less one.
	EffectAmplifier = "amplifier"
	// EffectDuration is how long an effect lasts, in seconds.
	EffectDuration = "duration"
	// EffectChance is how likely an effect is, from 0 to 1.
	EffectChance = "chance"
)

// Fields of UseModifiers.
const (
	// StartUsing says when a player may start using the item: StartUsingAlways, or by the rules of what it does.
	StartUsing = "start_using"
	// StartUsingAlways lets a player use it at any time, so a food when not hungry.
	StartUsingAlways = "always"
)

// Fields of Repairable.
const (
	// RepairItems are its rules, each with Items and RepairAmount.
	RepairItems = "repair_items"
	// Items are the items of a rule, each with ItemName or ItemTags.
	Items = "items"
	// ItemName is the name of an item.
	ItemName = "name"
	// ItemTags is an expression that asks for a tag, such as q.all_tags('minecraft:planks').
	ItemTags = "tags"
	// RepairAmount is the expression for how much a rule repairs.
	RepairAmount = "repair_amount"
)

// In is the component called name in an item's data, nil without one.
func In(data map[string]any, name string) any {
	components, _ := data[Components].(map[string]any)
	return components[name]
}

// Fields is the component called name in an item's data when it is one with fields.
func Fields(data map[string]any, name string) (fields map[string]any, ok bool) {
	fields, ok = In(data, name).(map[string]any)
	return fields, ok
}
