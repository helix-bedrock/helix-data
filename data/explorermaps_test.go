package data_test

import (
	"io/fs"
	"regexp"
	"strings"
	"testing"

	"github.com/helix-bedrock/helix-data/data"
	"github.com/helix-bedrock/helix-data/data/files"
)

// TestExplorerMaps checks that every destination the loot tables and trades name is in the list,
// and that no two maps share a name or a data value.
func TestExplorerMaps(t *testing.T) {
	list, err := data.ReadExplorerMaps()
	if err != nil {
		t.Fatal(err)
	}
	names, metas := map[string]bool{}, map[int16]bool{}
	for _, m := range list {
		if names[m.Name] || names[m.OldName] || metas[m.Meta] || m.Radius <= 0 || m.Structure == "" {
			t.Errorf("wrong or twice: %+v", m)
		}
		names[m.Name], metas[m.Meta] = true, true
		if m.OldName != "" {
			names[m.OldName] = true
		}
	}
	destination := regexp.MustCompile(`"destination"\s*:\s*"([^"]+)"`)
	named := 0
	for _, dir := range []string{"vanilla/loot_tables", "vanilla/trading"} {
		err := fs.WalkDir(files.Files(), dir, func(name string, _ fs.DirEntry, err error) error {
			if err != nil || !strings.HasSuffix(name, ".json") {
				return err
			}
			text, err := fs.ReadFile(files.Files(), name)
			for _, m := range destination.FindAllStringSubmatch(string(text), -1) {
				if named++; !names[m[1]] {
					t.Errorf("%s leads to %q, which is not in the list", name, m[1])
				}
			}
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	if named == 0 {
		t.Error("nothing leads to a structure")
	}
}
