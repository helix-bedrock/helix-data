package data_test

import (
	"bytes"
	"compress/gzip"
	"io"
	"io/fs"
	"path"
	"regexp"
	"testing"

	"github.com/helix-bedrock/helix-data/data"
	"github.com/helix-bedrock/helix-data/data/files"
)

// TestTrialSpawnerConfigs checks that the configs are exactly those the structures name, and that
// each has mobs that exist and loot tables that are there.
func TestTrialSpawnerConfigs(t *testing.T) {
	_, configs, err := data.ReadTrialSpawnerConfigs()
	if err != nil {
		t.Fatal(err)
	}
	entities, err := data.Entities()
	if err != nil {
		t.Fatal(err)
	}
	named := map[string]bool{}
	config := regexp.MustCompile(`minecraft:trial_chamber/[a-z_/]*/(normal|ominous)`)
	err = fs.WalkDir(files.Files(), "vanilla/structures/trial_chambers", func(name string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || path.Ext(name) != ".nbt" {
			return err
		}
		packed, err := fs.ReadFile(files.Files(), name)
		if err != nil {
			return err
		}
		zipped, err := gzip.NewReader(bytes.NewReader(packed))
		if err != nil {
			return err
		}
		raw, err := io.ReadAll(zipped)
		for _, found := range config.FindAll(raw, -1) {
			named[string(found)] = true
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(named) == 0 {
		t.Fatal("no structure names a config")
	}
	for name := range named {
		if _, ok := configs[name]; !ok {
			t.Errorf("structures name %s, which is not in the list", name)
		}
	}
	table := func(of, name string) {
		if _, err := fs.Stat(files.Files(), "vanilla/"+name); err != nil {
			t.Errorf("%s: %v", of, err)
		}
	}
	for name, c := range configs {
		if !named[name] {
			t.Errorf("no structure names %s", name)
		}
		if len(c.Mobs) == 0 || len(c.Rewards) == 0 || c.TotalMobs <= 0 || c.Cooldown <= 0 {
			t.Errorf("%s lacks something: %+v", name, c)
		}
		for _, m := range c.Mobs {
			if _, ok := entities[m.Entity]; !ok || m.Weight <= 0 {
				t.Errorf("%s: wrong mob %+v", name, m)
			}
			if m.Equipment != "" {
				table(name, m.Equipment)
			}
		}
		for _, r := range c.Rewards {
			table(name, r.Table)
		}
		table(name, c.OminousDrops)
	}
}
