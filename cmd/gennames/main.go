// Command gennames writes the name packages blockname, itemname, entityname,
// statename, biomename, effectname, enchantname, featurename, structurename,
// commandname, commandenum, commandword and messagekey from the vanilla tables in
// data/files: every block, item (that is not also a block), entity type and
// block state name of the current version, plus every string a block state
// takes, every biome, effect, enchantment, world generation feature and structure, every
// command with the lists and words it takes, and the keys of the lines
// clients show in their own language, as documented constants.
//
// Run it with go generate ./... from the repo root after the tables change.
package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"go/format"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"unicode"

	"github.com/helix-bedrock/helix-data/identifier"
	"github.com/helix-bedrock/helix-data/worldgentable"

	"github.com/helix-bedrock/helix-data/blockstate"
	"github.com/helix-bedrock/helix-data/entitytable"
	"github.com/helix-bedrock/helix-data/itemtable"
)

// main parses the flags, runs gen and prints its error, if any.
func main() {
	root := flag.String("root", ".", "helix-data repo root")
	flag.Parse()
	if err := gen(*root); err != nil {
		fmt.Fprintln(os.Stderr, "gennames:", err)
		os.Exit(1) //nolint:forbidigo // a command reports failure through its exit status
	}
}

// stateInfo is what the generator learns about one block state name.
type stateInfo struct {
	// kind is "int", "string" or "bool": the Go-side type of the values.
	kind string
	// ints and strs are the values seen, for int and string states.
	ints map[int32]bool
	strs map[string]bool
	// blocks are the blocks that have the state.
	blocks map[string]bool
}

// gen reads the tables under root/data/files and writes the packages.
func gen(root string) error {
	files := filepath.Join(root, "data", "files")
	f, err := os.Open(filepath.Join(files, "block_states.nbt")) //nolint:gosec // the path is the repo root passed on the command line
	if err != nil {
		return err
	}
	states, err := blockstate.ReadNBT(f)
	_ = f.Close()
	if err != nil {
		return fmt.Errorf("read block states: %w", err)
	}

	blockStates := map[string]int{}
	stateNames := map[string]*stateInfo{}
	values := map[string]map[string]bool{} // string value -> states that take it
	for _, s := range states {
		blockStates[s.Name]++
		for p, v := range s.Properties {
			in := stateNames[p]
			if in == nil {
				in = &stateInfo{ints: map[int32]bool{}, strs: map[string]bool{}, blocks: map[string]bool{}}
				stateNames[p] = in
			}
			in.blocks[s.Name] = true
			switch v := v.(type) {
			case int32:
				in.kind = "int"
				in.ints[v] = true
			case string:
				in.kind = "string"
				in.strs[v] = true
				if values[v] == nil {
					values[v] = map[string]bool{}
				}
				values[v][p] = true
			case uint8:
				in.kind = "bool"
			default:
				return fmt.Errorf("state %s of %s: value of type %T", p, s.Name, v)
			}
		}
	}

	var items []struct {
		Name string `json:"name"`
	}
	if err := readItems(filepath.Join(files, "items.json"), &items); err != nil {
		return err
	}
	var entities map[string]json.RawMessage
	if err := readEntities(filepath.Join(files, "entities.json"), &entities); err != nil {
		return err
	}

	if err := writeBlocks(root, blockStates); err != nil {
		return err
	}
	if err := writeItems(root, items, blockStates); err != nil {
		return err
	}
	if err := writeEntities(root, entities); err != nil {
		return err
	}
	if err := writeStates(root, stateNames, values); err != nil {
		return err
	}
	return writeWords(root, files)
}

// writeWords writes the packages of names that come from lists of words: biomename from the biome
// ID table, effectname, enchantname, featurename and structurename from the lists the commands take, and
// what writeCommands and writeMessages write.
func writeWords(root, files string) error {
	b, err := os.ReadFile(filepath.Join(files, "worldgen.json")) //nolint:gosec // under the repo root passed on the command line
	if err != nil {
		return err
	}
	t, err := worldgentable.Load(b)
	if err != nil {
		return err
	}
	var ids struct {
		Biomes map[string]int `json:"biomes"`
	}
	if err := t.Decode("biome_ids", &ids); err != nil {
		return err
	}
	biomes := make([]string, 0, len(ids.Biomes))
	for name := range ids.Biomes {
		biomes = append(biomes, identifier.Short(name))
	}
	if err := writeNames(root, "biomename", "biome", bareName, biomes); err != nil {
		return err
	}
	if b, err = os.ReadFile(filepath.Join(files, "bds", "commands.json")); err != nil { //nolint:gosec // as above
		return err
	}
	var commands commandList
	if err := json.Unmarshal(b, &commands); err != nil {
		return fmt.Errorf("commands.json: %w", err)
	}
	if err := writeNames(root, "effectname", "effect", bareName, commands.Enums[enumEffect]); err != nil {
		return err
	}
	if err := writeNames(root, "enchantname", "enchantment", bareName, commands.Enums[enumEnchant]); err != nil {
		return err
	}
	if err := writeNames(root, "featurename", "world generation feature", fullName, commands.Enums[enumFeatures]); err != nil {
		return err
	}
	if err := writeNames(root, "structurename", "structure", fullName, commands.SoftEnums[enumStructures]); err != nil {
		return err
	}
	if err := writeCommands(root, commands); err != nil {
		return err
	}
	return writeMessages(root, filepath.Join(files, "bds", "message_keys.json"))
}

// commandList is what the generator reads of commands.json.
type commandList struct {
	// Commands are the commands BDS has.
	Commands []struct {
		// Name is what is typed after the slash.
		Name string `json:"name"`
	} `json:"commands"`
	// Enums are the words of each fixed list, by the list's name.
	Enums map[string][]string `json:"enums"`
	// SoftEnums are the words of each list that can change while the server runs.
	SoftEnums map[string][]string `json:"soft_enums"`
}

// The lists of the command list whose words have a package of their own.
const (
	enumEffect   = "Effect"
	enumEnchant  = "Enchant"
	enumFeatures = "features"
	// enumStructures are the structures /locate finds, all with a namespace.
	enumStructures = "StructureFeature"
)

// writeCommands writes commandname, commandenum and commandword: the commands, their lists of
// words, and every word without a namespace, with the lists that take it.
func writeCommands(root string, c commandList) error {
	names := make([]string, 0, len(c.Commands))
	for _, one := range c.Commands {
		names = append(names, one.Name)
	}
	if err := writeNames(root, "commandname", "command", "what is typed after the slash", names); err != nil {
		return err
	}
	lists := map[string]bool{}
	taken := map[string]map[string]bool{} // word -> lists that take it
	for _, enums := range []map[string][]string{c.Enums, c.SoftEnums} {
		for list, words := range enums {
			// A fixed word of a syntax is sent as a list of its own name with that word alone.
			if !slices.Equal(words, []string{list}) {
				lists[list] = true
			}
			if list == enumEffect || list == enumEnchant || list == enumFeatures {
				continue
			}
			for _, w := range words {
				if strings.Contains(w, ":") {
					continue
				}
				if taken[w] == nil {
					taken[w] = map[string]bool{}
				}
				taken[w][list] = true
			}
		}
	}
	if err := writeNames(root, "commandenum", "list of command words", "the name clients are sent", sortedKeys(lists)); err != nil {
		return err
	}
	entries := make([]entry, 0, len(taken))
	for w, of := range taken {
		id, err := goName(w)
		if err != nil {
			return err
		}
		entries = append(entries, entry{id, w, wrap(fmt.Sprintf("%s is the word %q, taken by %s.", id, w, strings.Join(sortedKeys(of), ", ")))})
	}
	return writeFile(root, "commandword", "Every word without a namespace that a command of the current version takes.", entries)
}

// writeMessages writes messagekey from the key list at path.
func writeMessages(root, path string) error {
	b, err := os.ReadFile(path) //nolint:gosec // under the repo root passed on the command line
	if err != nil {
		return err
	}
	var doc struct {
		Keys []string `json:"keys"`
	}
	if err := json.Unmarshal(b, &doc); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	return writeNames(root, "messagekey", "message", "its key in the client's language files", doc.Keys)
}

// How a package's constants are written, for its doc comment.
const (
	// bareName is a name as the game's files and commands write it.
	bareName = "its name without a namespace"
	// fullName is a name with its namespace.
	fullName = "its full name"
)

// writeNames writes a package with one constant per name of a kind of thing, written as by says.
func writeNames(root, pkg, kind, by string, names []string) error {
	if len(names) == 0 {
		return fmt.Errorf("%s: no names", pkg)
	}
	entries := make([]entry, 0, len(names))
	for _, name := range names {
		id, err := goName(name)
		if err != nil {
			return err
		}
		entries = append(entries, entry{id, name, []string{fmt.Sprintf("%s is the %s %s.", id, kind, name)}})
	}
	return writeFile(root, pkg, fmt.Sprintf("Every %s of the current version, by %s.", kind, by), entries)
}

// readItems decodes the item list of the items.json at path (see
// itemtable) into v.
func readItems(path string, v any) error {
	b, err := os.ReadFile(path) //nolint:gosec // the path is under the repo root passed on the command line
	if err != nil {
		return err
	}
	t, err := itemtable.Load(b)
	if err != nil {
		return err
	}
	return t.Decode("items", v)
}

// readEntities decodes the entity definitions of the entities.json at path
// (see entitytable), keyed by identifier, into v.
func readEntities(path string, v any) error {
	b, err := os.ReadFile(path) //nolint:gosec // the path is under the repo root passed on the command line
	if err != nil {
		return err
	}
	t, err := entitytable.Load(b)
	if err != nil {
		return err
	}
	return t.Decode(entitytable.TableEntities, v)
}

// header starts every generated file.
const header = "// Code generated by cmd/gennames from data/files; DO NOT EDIT.\n\n"

// entry is one constant: its Go name, value and doc comment lines.
type entry struct {
	name, value string
	doc         []string
}

// writeFile formats and writes one package's names.go.
func writeFile(root, pkg, groupDoc string, entries []entry) error {
	sort.Slice(entries, func(i, j int) bool { return entries[i].name < entries[j].name })
	seen := map[string]string{}
	var b bytes.Buffer
	b.WriteString(header)
	fmt.Fprintf(&b, "package %s\n\n// %s\nconst (\n", pkg, groupDoc)
	for _, e := range entries {
		if other, dup := seen[e.name]; dup {
			return fmt.Errorf("%s: %q and %q are both %s", pkg, other, e.value, e.name)
		}
		seen[e.name] = e.value
		for _, d := range e.doc {
			fmt.Fprintf(&b, "\t// %s\n", d)
		}
		fmt.Fprintf(&b, "\t%s = %q\n", e.name, e.value)
	}
	b.WriteString(")\n")
	src, err := format.Source(b.Bytes())
	if err != nil {
		return fmt.Errorf("%s: format: %w", pkg, err)
	}
	dir := filepath.Join(root, pkg)
	return os.WriteFile(filepath.Join(dir, "names.go"), src, 0o644) //nolint:gosec // source file, world-readable like the rest of the repo
}

// writeBlocks writes blockname: one constant per block.
func writeBlocks(root string, blocks map[string]int) error {
	entries := make([]entry, 0, len(blocks))
	for name, n := range blocks {
		id, err := goName(name)
		if err != nil {
			return err
		}
		entries = append(entries, entry{id, name, []string{
			fmt.Sprintf("%s is the block %s (%s).", id, name, plural(n, "state")),
		}})
	}
	return writeFile(root, "blockname", "Every block of the current version, by its full name.", entries)
}

// writeItems writes itemname: one constant per item that is not a block.
func writeItems(root string, items []struct {
	Name string `json:"name"`
}, blocks map[string]int,
) error {
	entries := make([]entry, 0, len(items))
	for _, it := range items {
		if _, isBlock := blocks[it.Name]; isBlock {
			continue
		}
		id, err := goName(it.Name)
		if err != nil {
			return err
		}
		entries = append(entries, entry{id, it.Name, []string{
			fmt.Sprintf("%s is the item %s.", id, it.Name),
		}})
	}
	return writeFile(root, "itemname", "Every item of the current version that is not also a block, by its full name.\n// Items that place a block of the same name are in package blockname.", entries)
}

// writeEntities writes entityname: one constant per entity type.
func writeEntities(root string, entities map[string]json.RawMessage) error {
	entries := make([]entry, 0, len(entities))
	for name := range entities {
		id, err := goName(name)
		if err != nil {
			return err
		}
		entries = append(entries, entry{id, name, []string{
			fmt.Sprintf("%s is the entity type %s.", id, name),
		}})
	}
	return writeFile(root, "entityname", "Every entity type of the current version, by its identifier.", entries)
}

// writeStates writes statename: one constant per state name, and one per
// string value a state takes, named Value + the value.
func writeStates(root string, states map[string]*stateInfo, values map[string]map[string]bool) error {
	entries := make([]entry, 0, len(states)+len(values))
	for name, in := range states {
		id, err := goName(name)
		if err != nil {
			return err
		}
		if bare, ok := strings.CutPrefix(name, "minecraft:"); ok && states[bare] != nil {
			// Both "minecraft:x" and "x" exist (facing_direction): the
			// namespaced one keeps its namespace in its Go name.
			id = "Minecraft" + id
		}
		var kind string
		switch in.kind {
		case "int":
			lo, hi := minMax(in.ints)
			kind = fmt.Sprintf("an int from %d to %d", lo, hi)
		case "string":
			kind = "a string: " + strings.Join(sortedKeys(in.strs), ", ")
		default:
			kind = "a bool (a byte, 0 or 1)"
		}
		blocks := sortedKeys(in.blocks)
		who := fmt.Sprintf("%d blocks have it, such as %s.", len(blocks), blocks[0])
		if len(blocks) == 1 {
			who = "Only " + blocks[0] + " has it."
		}
		entries = append(entries, entry{id, name, wrap(fmt.Sprintf("%s is the block state %s, %s. %s", id, name, kind, who))})
	}
	for v, of := range values {
		id, err := goName(v)
		if err != nil {
			return err
		}
		id = "Value" + id
		entries = append(entries, entry{id, v, wrap(fmt.Sprintf(
			"%s is the state value %q, taken by %s.", id, v, strings.Join(sortedKeys(of), ", ")))})
	}
	return writeFile(root, "statename", "Every block state name of the current version, and every string value a\n// block state takes (Value...).", entries)
}

// goName turns "minecraft:acacia_boat" or "facing_direction" into
// "AcaciaBoat" or "FacingDirection".
func goName(full string) (string, error) {
	_, s, _ := strings.Cut(full, ":")
	if !strings.Contains(full, ":") {
		s = full
	}
	var b strings.Builder
	up := true
	for _, r := range s {
		switch {
		case r == '_' || r == '.' || r == '-' || r == ' ':
			up = true
		case unicode.IsLetter(r) || unicode.IsDigit(r):
			if up {
				r = unicode.ToUpper(r)
				up = false
			}
			b.WriteRune(r)
		default:
			return "", fmt.Errorf("name %q: no Go name for %q", full, r)
		}
	}
	out := b.String()
	if out == "" {
		return "", fmt.Errorf("name %q: no letters or digits", full)
	}
	if unicode.IsDigit(rune(out[0])) {
		out = "N" + out
	}
	return out, nil
}

// plural says n things, with one and many as the noun forms.
func plural(n int, forms ...string) string {
	one, many := forms[0], forms[0]+"s"
	if len(forms) > 1 {
		many = forms[1]
	}
	if n == 1 {
		return "1 " + one
	}
	return fmt.Sprintf("%d %s", n, many)
}

// sortedKeys returns m's keys in order.
func sortedKeys[K interface{ ~string }](m map[K]bool) []K {
	keys := make([]K, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return keys
}

// minMax returns the lowest and highest of m's keys.
func minMax(m map[int32]bool) (lo, hi int32) {
	first := true
	for v := range m {
		if first || v < lo {
			lo = v
		}
		if first || v > hi {
			hi = v
		}
		first = false
	}
	return lo, hi
}

// wrap splits a doc sentence into lines of at most about 76 characters.
func wrap(s string) []string {
	var lines []string
	var cur strings.Builder
	for _, w := range strings.Fields(s) {
		if cur.Len() > 0 && cur.Len()+1+len(w) > 76 {
			lines = append(lines, cur.String())
			cur.Reset()
		}
		if cur.Len() > 0 {
			cur.WriteByte(' ')
		}
		cur.WriteString(w)
	}
	return append(lines, cur.String())
}
