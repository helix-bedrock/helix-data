// Package item reads the item types the bds-dump add-on printed to the BDS
// console, and writes and reads them as a data file.
package item

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"slices"
	"strings"
)

// Item is one item type as BDS reports it.
type Item struct {
	// Name is the item's identifier, such as "minecraft:stone".
	Name string `json:"name"`
	// MaxStack is how many fit in one stack (ItemStack.maxAmount).
	MaxStack int `json:"maxStack"`
	// Tags are the item's tags (ItemStack.getTags()), such as
	// "minecraft:is_armor".
	Tags []string `json:"tags,omitempty"`
	// Components are the type IDs of the components the Script API exposes
	// for the item (ItemStack.getComponents()).
	Components []string `json:"components,omitempty"`
	// Hidden is set for an item commands do not know by its name. It comes from the
	// creative inventory or by an old name and data value (spawn_egg 51 is the NPC's egg).
	Hidden bool `json:"hidden,omitempty"`
}

// logPrefix starts every item line the add-on prints.
const logPrefix = "HELIXDUMP-ITEM "

// FromLog reads the HELIXDUMP-ITEM lines of a BDS console log. Other lines
// are ignored. The result is sorted by name.
func FromLog(r io.Reader) ([]Item, error) {
	var items []Item
	seen := map[string]bool{}
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 64*1024), 1<<20)
	for line := 1; sc.Scan(); line++ {
		_, rest, ok := strings.Cut(sc.Text(), logPrefix)
		if !ok {
			continue
		}
		var it Item
		if err := json.Unmarshal([]byte(rest), &it); err != nil {
			return nil, fmt.Errorf("item: log line %d: %w", line, err)
		}
		if it.Name == "" || it.MaxStack < 1 || it.MaxStack > 255 {
			return nil, fmt.Errorf("item: log line %d: bad item %+v", line, it)
		}
		if seen[it.Name] {
			return nil, fmt.Errorf("item: log line %d: %s listed twice", line, it.Name)
		}
		seen[it.Name] = true
		items = append(items, it)
	}
	if err := sc.Err(); err != nil {
		return nil, fmt.Errorf("item: read log: %w", err)
	}
	if len(items) == 0 {
		return nil, fmt.Errorf("item: no %q lines in the log", strings.TrimSpace(logPrefix))
	}
	return AddPinned(items), nil
}

// pinned are items the Script API cannot make an ItemStack of, so the add-on prints no
// line for them, with their values read from BDS 1.26.60 instead.
var pinned = []Item{
	// WrittenBookItem: its constructor sets the max stack size to 16 (byte)
	// and adds minecraft:lectern_books; registerItems adds minecraft:bookshelf_books.
	// The book and quill's constructor beside it sets 1, as its dump line says.
	{Name: "minecraft:written_book", MaxStack: 16, Tags: []string{"minecraft:bookshelf_books", "minecraft:lectern_books"}},
	// The two spawn eggs commands do not know (measured on BDS 1.26.70).
	{Name: "minecraft:agent_spawn_egg", MaxStack: 64, Tags: []string{"minecraft:spawn_egg"}, Hidden: true},
	{Name: "minecraft:npc_spawn_egg", MaxStack: 64, Tags: []string{"minecraft:spawn_egg"}, Hidden: true},
}

// AddPinned adds the pinned items missing from items and sorts them by name.
func AddPinned(items []Item) []Item {
	for _, p := range pinned {
		if !slices.ContainsFunc(items, func(it Item) bool { return it.Name == p.Name }) {
			items = append(items, p)
		}
	}
	slices.SortFunc(items, func(a, b Item) int { return strings.Compare(a.Name, b.Name) })
	return items
}

// WriteJSON writes items as an indented JSON array.
func WriteJSON(w io.Writer, items []Item) error {
	b, err := json.MarshalIndent(items, "", "  ")
	if err != nil {
		return fmt.Errorf("item: encode: %w", err)
	}
	_, err = w.Write(append(b, '\n'))
	return err
}

// ReadJSON reads items written by WriteJSON.
func ReadJSON(r io.Reader) ([]Item, error) {
	var items []Item
	if err := json.NewDecoder(r).Decode(&items); err != nil {
		return nil, fmt.Errorf("item: decode: %w", err)
	}
	return items, nil
}
