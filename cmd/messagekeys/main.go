// Command messagekeys writes data/files/bds/message_keys.json: the keys of the lines a server has
// clients show in their own language, read from the vanilla resource pack's texts/en_US.lang that
// comes with BDS. Only the keys are kept, not the texts. Package messagekey is generated from it.
//
//	go run ./cmd/messagekeys -version 1.26.70.3 -lang <bds>/resource_packs/vanilla/texts/en_US.lang
package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// families are the starts of the keys servers send. The rest of the file is the client's own
// screens, or names that follow from an item's, a block's or an entity's.
var families = []string{
	"command.", "commands.", "createWorldScreen.gameMode.", "death.", "effect.", "gameMode.", "item.worldbuilder.",
	"multiplayer.", "potion.", "raid.", "record.", "seargeSays.", "tile.bed.", "tile.respawn_anchor.",
}

// comment starts a line of the language file that is not a key.
const comment = "##"

// document is message_keys.json.
type document struct {
	// Note says what the file is.
	Note string `json:"note"`
	// Version is the BDS version the keys are from.
	Version string `json:"version"`
	// Keys are the keys, sorted.
	Keys []string `json:"keys"`
}

// main parses the flags, runs gen and prints its error, if any.
func main() {
	root := flag.String("root", ".", "helix-data repo root")
	lang := flag.String("lang", "", "texts/en_US.lang of the vanilla resource pack")
	version := flag.String("version", "", "BDS version the file is from")
	flag.Parse()
	if err := gen(*root, *lang, *version); err != nil {
		fmt.Fprintln(os.Stderr, "messagekeys:", err)
		os.Exit(1) //nolint:forbidigo // a command reports failure through its exit status
	}
}

// gen reads the language file and writes the keys of the families.
func gen(root, lang, version string) error {
	f, err := os.Open(lang) //nolint:gosec // the path is given on the command line
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()
	doc := document{Note: "Keys of the lines clients show in their own language, from the vanilla resource pack's texts.", Version: version}
	sc := bufio.NewScanner(f)
	sc.Buffer(nil, 1<<20)
	for sc.Scan() {
		key, _, ok := strings.Cut(sc.Text(), "=")
		if !ok || strings.HasPrefix(key, comment) {
			continue
		}
		if slices.ContainsFunc(families, func(family string) bool { return strings.HasPrefix(key, family) }) {
			doc.Keys = append(doc.Keys, key)
		}
	}
	if err := sc.Err(); err != nil {
		return fmt.Errorf("%s: %w", lang, err)
	}
	if len(doc.Keys) == 0 {
		return fmt.Errorf("%s: no keys", lang)
	}
	slices.Sort(doc.Keys)
	doc.Keys = slices.Compact(doc.Keys)
	b, err := json.MarshalIndent(doc, "", " ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(root, "data", "files", "bds", "message_keys.json"), append(b, '\n'), 0o644) //nolint:gosec // a data file, world-readable like the rest of the repo
}
