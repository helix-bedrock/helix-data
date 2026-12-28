package data

import (
	"bytes"
	_ "embed"
	"errors"
	"fmt"

	"github.com/helix-bedrock/helix-data/itemname"
	"github.com/helix-bedrock/helix-data/itemtable"
	"github.com/helix-bedrock/helix-data/worldgentable"
	"github.com/helix-bedrock/protocol"
	"github.com/helix-bedrock/protocol/packet"
)

//go:embed files/bds/packets/item_registry.bin
var itemRegistry []byte

// ItemRegistry returns every item of [Version] as BDS sends it to joining
// players in its ItemRegistry packet, in BDS's order: name, network ID,
// whether it is component based, version and component data. Each call
// decodes a fresh copy.
func ItemRegistry() ([]protocol.ItemEntry, error) {
	var pk packet.ItemRegistry
	if err := decodePacket(&pk, itemRegistry, 0); err != nil {
		return nil, fmt.Errorf("data: item registry: %w", err)
	}
	return pk.Items, nil
}

//go:embed files/bds/packets/biome_definition_list.bin
var biomeDefinitions []byte

// BiomeDefinitions returns the BiomeDefinitionList packet BDS sends joining
// players: every biome with its ID, climate, tags and the data clients use
// to generate chunks themselves, and the string list those refer to. Each
// call decodes a fresh copy.
func BiomeDefinitions() (*packet.BiomeDefinitionList, error) {
	var pk packet.BiomeDefinitionList
	if err := decodePacket(&pk, biomeDefinitions, 0); err != nil {
		return nil, fmt.Errorf("data: biome definitions: %w", err)
	}
	return &pk, nil
}

// BiomeIDs returns the numeric ID of every vanilla biome of [Version], the
// ID chunks store, as BDS registers them (the biome_ids table of
// worldgen.json). Each call decodes a fresh copy.
func BiomeIDs() (map[string]int16, error) {
	var doc struct {
		Biomes map[string]int16 `json:"biomes"`
	}
	if err := worldgentable.Decode(worldgentable.TableBiomeIDs, &doc); err != nil {
		return nil, fmt.Errorf("data: biome IDs: %w", err)
	}
	return doc.Biomes, nil
}

//go:embed files/bds/packets/available_actor_identifiers.bin
var actorIdentifiers []byte

// ActorIdentifiers returns the AvailableActorIdentifiers packet BDS sends
// joining players: every entity type the client may see. Each call decodes
// a fresh copy.
func ActorIdentifiers() (*packet.AvailableActorIdentifiers, error) {
	var pk packet.AvailableActorIdentifiers
	if err := decodePacket(&pk, actorIdentifiers, 0); err != nil {
		return nil, fmt.Errorf("data: actor identifiers: %w", err)
	}
	return &pk, nil
}

//go:embed files/bds/packets/creative_content.bin
var creativeContent []byte

// CreativeContent returns the CreativeContent packet BDS sends joining
// players: the creative inventory's groups and items. Each call decodes a
// fresh copy.
func CreativeContent() (*packet.CreativeContent, error) {
	shield, err := shieldID()
	if err != nil {
		return nil, err
	}
	var pk packet.CreativeContent
	if err := decodePacket(&pk, creativeContent, shield); err != nil {
		return nil, fmt.Errorf("data: creative content: %w", err)
	}
	return &pk, nil
}

//go:embed files/bds/packets/crafting_data.bin
var craftingData []byte

// CraftingData returns the CraftingData packet BDS sends joining players:
// every recipe, potion and container mix, and material reducer. Each call
// decodes a fresh copy.
func CraftingData() (*packet.CraftingData, error) {
	shield, err := shieldID()
	if err != nil {
		return nil, err
	}
	var pk packet.CraftingData
	if err := decodePacket(&pk, craftingData, shield); err != nil {
		return nil, fmt.Errorf("data: crafting data: %w", err)
	}
	return &pk, nil
}

// shieldID returns the shield's network ID, which item stacks on the wire
// depend on.
func shieldID() (int32, error) {
	items, err := ItemRegistry()
	if err != nil {
		return 0, err
	}
	for _, it := range items {
		if it.Name == itemname.Shield {
			return int32(it.RuntimeID), nil
		}
	}
	return 0, errors.New("data: no minecraft:shield in the item registry")
}

// decodePacket decodes an embedded packet payload into pk.
func decodePacket(pk packet.Packet, b []byte, shield int32) (err error) {
	defer func() {
		// The protocol reader stops on bad input by panicking; the data is
		// embedded and checked when written, so this only guards changes.
		if v := recover(); v != nil {
			err = fmt.Errorf("decode: %v", v)
		}
	}()
	buf := bytes.NewBuffer(b)
	pk.Marshal(protocol.NewReader(buf, shield, false))
	if buf.Len() != 0 {
		return fmt.Errorf("%d bytes left", buf.Len())
	}
	return nil
}

//go:embed files/bds/packets/start_game_blocks.bin
var startGameBlocks []byte

// BlockDefinitions returns the block definitions BDS sends joining players
// in StartGame: the vanilla blocks defined by data (components, states,
// geometry) rather than built into the client. Without them the client
// does not know those blocks.
func BlockDefinitions() ([]protocol.BlockEntry, error) {
	var pk blockList
	if err := decodePacket(&pk, startGameBlocks, 0); err != nil {
		return nil, fmt.Errorf("data: start game blocks: %w", err)
	}
	return pk.blocks, nil
}

// blockList reads StartGame's block list on its own.
type blockList struct{ blocks []protocol.BlockEntry }

func (*blockList) ID() uint32               { return 0 }
func (b *blockList) Marshal(io protocol.IO) { protocol.Slice(io, &b.blocks) }

//go:embed files/bds/packets/voxel_shapes.bin
var voxelShapes []byte

// VoxelShapes returns the VoxelShapes packet BDS sends joining players
// before StartGame: the named block shapes the client uses.
func VoxelShapes() (*packet.VoxelShapes, error) {
	return joinPacket[packet.VoxelShapes](voxelShapes, "voxel shapes")
}

//go:embed files/bds/packets/jigsaw_structure_data.bin
var jigsawStructureData []byte

// JigsawStructureData returns the JigsawStructureData packet BDS sends
// joining players before StartGame.
func JigsawStructureData() (*packet.JigsawStructureData, error) {
	return joinPacket[packet.JigsawStructureData](jigsawStructureData, "jigsaw structure data")
}

// ItemEquipment returns, as BDS checks them, the armour slot of every item
// a player may wear (0 head, 1 chest, 2 legs, 3 feet) and the items the
// offhand accepts. Each call decodes a fresh copy.
func ItemEquipment() (armorSlots map[string]uint8, offhand []string, err error) {
	var doc struct {
		ArmorSlots map[string]uint8 `json:"armorSlots"`
		Offhand    []string         `json:"offhand"`
	}
	if err := itemtable.Decode("item_equipment", &doc); err != nil {
		return nil, nil, fmt.Errorf("data: item equipment: %w", err)
	}
	return doc.ArmorSlots, doc.Offhand, nil
}

// BodyArmor is the items BDS 1.26.60 treats as body armour: horse,
// wolf and nautilus armour, which a mob wears in its body slot.
func BodyArmor() ([]string, error) {
	var doc struct {
		BodyArmor []string `json:"bodyArmor"`
	}
	if err := itemtable.Decode("item_equipment", &doc); err != nil {
		return nil, fmt.Errorf("data: body armour: %w", err)
	}
	return doc.BodyArmor, nil
}

// Mining is what BDS's mining speed rules read: the items whose speed BDS
// works out in code and every block type's tags.
type Mining struct {
	// TierTags are the block tags that ask for a digger of at least tier
	// 1, 2, 3 and 4 to count as the right tool.
	TierTags []string `json:"tierTags"`
	// Items are the tools, keyed by item name.
	Items map[string]MiningItem `json:"items"`
	// Sword, Shears and Mace are the block lists and tags of those rules.
	Sword  MiningSword  `json:"sword"`
	Shears MiningShears `json:"shears"`
	Mace   struct {
		Tag string `json:"tag"`
	} `json:"mace"`
	// Blocks are every block type's tags and whether it needs the right
	// tool, keyed by block name.
	Blocks map[string]MiningBlock `json:"blocks"`
}

// The rules of tools: how fast one breaks a block and how it wears.
const (
	// ToolDigger is a tool for blocks of one tag: a pickaxe, an axe, a shovel or a hoe.
	ToolDigger = "digger"
	// ToolSword is a sword.
	ToolSword = "sword"
	// ToolShears is shears.
	ToolShears = "shears"
	// ToolMace is a mace.
	ToolMace = "mace"
)

// MiningItem is a tool: Rule is "digger", "sword", "shears" or "mace". A
// digger mines blocks with Tag at Speed and counts as the right tool for
// blocks whose tier tag asks for at most Tier.
type MiningItem struct {
	Rule  string  `json:"rule"`
	Tag   string  `json:"tag"`
	Tier  int     `json:"tier"`
	Speed float32 `json:"speed"`
}

// MiningSword lists the blocks swords mine at 15, 30 and 1.5; Tag marks
// the blocks a sword is the right tool for.
type MiningSword struct {
	Tag      string   `json:"tag"`
	Speed15  []string `json:"speed15"`
	Speed30  []string `json:"speed30"`
	Speed1_5 []string `json:"speed1_5"`
}

// MiningShears lists the blocks shears mine at 15, 5 and 2 plus the
// Efficiency bonus (Tag also gives 5); Tag and CanDestroy mark the blocks
// shears are the right tool for.
type MiningShears struct {
	Tag        string   `json:"tag"`
	CanDestroy []string `json:"canDestroy"`
	Plus15     []string `json:"plus15"`
	Plus5      []string `json:"plus5"`
	Plus2      []string `json:"plus2"`
}

// MiningBlock is a block type's tags and whether it needs the right tool.
type MiningBlock struct {
	Tags      []string `json:"tags"`
	NeedsTool bool     `json:"needsTool"`
}

// MiningData returns the mining table. Each call decodes a fresh copy.
func MiningData() (*Mining, error) {
	var m Mining
	if err := itemtable.Decode("mining", &m); err != nil {
		return nil, fmt.Errorf("data: mining: %w", err)
	}
	return &m, nil
}

// BreakPlace is what BDS reads when a player breaks or places a block: how
// held items wear and which blocks a placed block may replace.
type BreakPlace struct {
	// Items are the items with a max damage, keyed by name.
	Items map[string]Durability `json:"items"`
	// Replaceable are the block types carrying BDS's replaceable
	// component: a block placed on one takes its place.
	Replaceable []string `json:"replaceable"`
	// NotReplacedBy lists, per replaceable block, the blocks that do not
	// replace it (light blocks are not replaced by light blocks).
	NotReplacedBy map[string][]string `json:"notReplacedBy"`
}

// Durability is an item's max damage and the rule it wears by when it
// breaks a block: "weapon" (2 on a block with a destroy time above 0),
// "digger" (1 on such a block), "shears" (1 on any block), "none", or
// "component" (a data-driven item component decides).
type Durability struct {
	MaxDamage int    `json:"maxDamage"`
	Rule      string `json:"rule"`
}

// BreakPlaceData returns the break and place table. Each call decodes a
// fresh copy.
func BreakPlaceData() (*BreakPlace, error) {
	var b BreakPlace
	if err := itemtable.Decode("break_place", &b); err != nil {
		return nil, fmt.Errorf("data: break and place: %w", err)
	}
	return &b, nil
}

// TrimData returns the armour trim patterns and materials BDS 1.26.70.3 sends.
func TrimData() (*packet.TrimData, error) {
	var doc struct {
		Patterns []struct {
			Item string `json:"item"`
			ID   string `json:"id"`
		} `json:"patterns"`
		Materials []struct {
			ID     string `json:"id"`
			Colour string `json:"colour"`
			Item   string `json:"item"`
		} `json:"materials"`
	}
	if err := itemtable.Decode("trim", &doc); err != nil {
		return nil, fmt.Errorf("data: trim data: %w", err)
	}
	pk := &packet.TrimData{}
	for _, p := range doc.Patterns {
		pk.Patterns = append(pk.Patterns, protocol.TrimPattern{ItemName: p.Item, PatternID: p.ID})
	}
	for _, m := range doc.Materials {
		pk.Materials = append(pk.Materials, protocol.TrimMaterial{MaterialID: m.ID, Colour: m.Colour, ItemName: m.Item})
	}
	return pk, nil
}

// ArmorValue is what a piece of armour gives its wearer.
type ArmorValue struct {
	// Protection is the armour points the piece gives.
	Protection int32 `json:"protection"`
	// Toughness is the armour toughness the piece gives.
	Toughness int32 `json:"toughness"`
	// Knockback is the knockback resistance the piece adds while worn (0 to 1, a share of
	// every push taken away); 0 for most pieces, 0.1 for netherite.
	Knockback float32 `json:"knockback"`
}

// ItemCombat is what BDS's items do in a fight: Damage is each item's melee
// damage, Armor each armour item's values, and HitWearOne the weapons that wear
// by 1 per hit where other durable items wear by 2.
type ItemCombat struct {
	Damage     map[string]int32      `json:"damage"`
	Armor      map[string]ArmorValue `json:"armor"`
	HitWearOne []string              `json:"hit_wear_one"`
}

// ItemCombatData returns the item combat table. Each call decodes a fresh copy.
func ItemCombatData() (*ItemCombat, error) {
	var c ItemCombat
	if err := itemtable.Decode("item_combat", &c); err != nil {
		return nil, fmt.Errorf("data: item combat: %w", err)
	}
	return &c, nil
}

// DamageAbsorption is what a worn item that takes hits in place of its wearer does (wolf armour).
type DamageAbsorption struct {
	// Causes names the damage causes it takes whole; any other goes past it to the wearer.
	Causes []string `json:"causes"`
	// Cracks are the points of durability left, falling, at which it shows a crack. Breaking shows
	// one too.
	Cracks []int32 `json:"cracks"`
	// CrackSound is the level sound of a crack.
	CrackSound string `json:"crack_sound"`
	// CrackParticle is the particle type of a crack, as [ParticleTypes] names it.
	CrackParticle string `json:"crack_particle"`
	// BreakSound is the level sound it breaks with.
	BreakSound string `json:"break_sound"`
}

// DamageAbsorptionData returns the items that take hits for their wearer, by name. Each call
// decodes a fresh copy.
func DamageAbsorptionData() (map[string]DamageAbsorption, error) {
	var doc map[string]DamageAbsorption
	if err := itemtable.Decode("damage_absorption", &doc); err != nil {
		return nil, fmt.Errorf("data: damage absorption: %w", err)
	}
	return doc, nil
}

// Enchantment is one of BDS's enchantments as the enchantments table of items.json holds it. MinCost
// and MaxCost are {a, b}: the cost at level l is a + b*l.
type Enchantment struct {
	ID           int16    `json:"id"`
	Name         string   `json:"name"`
	Translation  string   `json:"translation"`
	Frequency    int32    `json:"frequency"`
	Lootable     bool     `json:"lootable"`
	Primary      uint32   `json:"primary"`
	Secondary    uint32   `json:"secondary"`
	Group        int32    `json:"group"`
	Activation   uint8    `json:"activation"`
	MaxLevel     int32    `json:"max_level"`
	MinCost      [2]int32 `json:"min_cost"`
	MaxCost      [2]int32 `json:"max_cost"`
	Treasure     bool     `json:"treasure"`
	Discoverable bool     `json:"discoverable"`
}

// EnchantItem is what an item takes enchantments on and how well.
type EnchantItem struct {
	Slot  uint32 `json:"slot"`
	Value int32  `json:"value"`
}

// Enchanting is the enchantments table of helix-data's items.json: every enchantment, each item's
// enchant slot and value, each item's repair materials, the blocks bookshelf power
// passes through, and the words of an enchanting table's option names.
type Enchanting struct {
	Enchantments []Enchantment          `json:"enchantments"`
	Items        map[string]EnchantItem `json:"items"`
	Repair       map[string][]string    `json:"repair"`
	Transmit     []string               `json:"transmit"`
	Bookshelf    string                 `json:"bookshelf"`
	OptionWords  []string               `json:"option_words"`
}

// EnchantingData returns BDS's enchantment tables.
func EnchantingData() (*Enchanting, error) {
	var e Enchanting
	if err := itemtable.Decode("enchantments", &e); err != nil {
		return nil, fmt.Errorf("data: enchanting: %w", err)
	}
	return &e, nil
}

// CompostChances returns BDS 1.26.60's composter table: each item's percent chance that one
// of it raises a composter's fill level. Items not listed do not compost.
func CompostChances() (map[string]uint8, error) {
	var doc struct {
		Chances []struct {
			Item   string `json:"item"`
			Chance uint8  `json:"chance"`
		} `json:"chances"`
	}
	if err := itemtable.Decode("compost", &doc); err != nil {
		return nil, fmt.Errorf("data: compost chances: %w", err)
	}
	m := make(map[string]uint8, len(doc.Chances))
	for _, c := range doc.Chances {
		m[c.Item] = c.Chance
	}
	return m, nil
}
