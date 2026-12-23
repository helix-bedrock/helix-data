package data

import (
	_ "embed"
	"encoding/json"
	"fmt"
)

//go:embed files/bds/trial_spawner_configs.json
var trialSpawnerConfigs []byte

// TrialSpawnerConfig is what a trial spawner does: a spawner has one for normal and one for
// ominous runs.
type TrialSpawnerConfig struct {
	// TotalMobs is how many mobs one player's run spawns in all.
	TotalMobs float32 `json:"total_mobs"`
	// SimultaneousMobs is how many of them may be alive at once for one player.
	SimultaneousMobs float32 `json:"simultaneous_mobs"`
	// TotalMobsPerPlayer is added to TotalMobs for each player past the first.
	TotalMobsPerPlayer float32 `json:"total_mobs_added_per_player"`
	// SimultaneousMobsPerPlayer is added to SimultaneousMobs for each player past the first.
	SimultaneousMobsPerPlayer float32 `json:"simultaneous_mobs_added_per_player"`
	// Cooldown is the ticks from a finished run to the spawner waiting again.
	Cooldown int32 `json:"target_cooldown_length"`
	// SpawnRange is how far from the spawner a mob may spawn, in blocks.
	SpawnRange int32 `json:"spawn_range"`
	// TicksBetweenSpawns is the ticks between two spawns.
	TicksBetweenSpawns int32 `json:"ticks_between_spawn"`
	// Mobs are the mobs it spawns, one picked by weight each time.
	Mobs []TrialSpawnerMob `json:"spawn_potentials"`
	// Rewards are the loot tables of the reward, one picked by weight for each run.
	Rewards []WeightedTable `json:"loot_tables_to_eject"`
	// OminousDrops is the loot table of what an ominous run drops on its players.
	OminousDrops string `json:"items_to_drop_when_ominous"`
}

// TrialSpawnerMob is a mob a trial spawner may spawn.
type TrialSpawnerMob struct {
	// Entity is its type, a constant of package entityname.
	Entity string `json:"entity"`
	// Size is the size the config gives a slime, nil for none. BDS saves and sends it, but it changes
	// nothing: a slime of a trial spawner has a random size.
	Size *int32 `json:"size"`
	// Baby makes it a baby.
	Baby bool `json:"baby"`
	// Equipment is the loot table of what it wears and holds, empty for its own.
	Equipment string `json:"equipment"`
	// Weight is its weight among the config's mobs.
	Weight int32 `json:"weight"`
}

// WeightedTable is a loot table in a list one is picked from.
type WeightedTable struct {
	// Table is the path of the loot table.
	Table string `json:"table"`
	// Weight is its weight in the list.
	Weight int32 `json:"weight"`
}

// ReadTrialSpawnerConfigs reads what trial spawners do: without a config, and by the name of the
// config structures give. Each call decodes a fresh copy.
func ReadTrialSpawnerConfigs() (without TrialSpawnerConfig, named map[string]TrialSpawnerConfig, err error) {
	var doc struct {
		// Defaults is a whole config.
		Defaults json.RawMessage `json:"defaults"`
		// Configs are the fields of each named config that differ from Defaults.
		Configs map[string]json.RawMessage `json:"configs"`
	}
	if err := json.Unmarshal(trialSpawnerConfigs, &doc); err != nil {
		return without, nil, fmt.Errorf("data: trial spawner configs: %w", err)
	}
	if err := json.Unmarshal(doc.Defaults, &without); err != nil {
		return without, nil, fmt.Errorf("data: trial spawner without a config: %w", err)
	}
	named = make(map[string]TrialSpawnerConfig, len(doc.Configs))
	for name, own := range doc.Configs {
		var c TrialSpawnerConfig
		for _, part := range []json.RawMessage{doc.Defaults, own} {
			if err := json.Unmarshal(part, &c); err != nil {
				return without, nil, fmt.Errorf("data: trial spawner config %s: %w", name, err)
			}
		}
		named[name] = c
	}
	return without, named, nil
}
