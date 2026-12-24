package gamenpcs

import (
	"encoding/json"
	"fmt"
	"hash/fnv"
	"io/fs"
	"math/rand"
)

// VillagerDataPath is the data file that defines random villager spawns and
// default talk lines per location.
const VillagerDataPath = "assets/entities/npcs/villagers.json"

// VillagerSpawnPoint is one allowed world-space spawn point for a villager.
type VillagerSpawnPoint struct {
	X int `json:"x"`
	Y int `json:"y"`
}

// VillagerLocationConfig controls the random villager count for one location.
// Allowed spawn points come from the map's NpcSpawns layer.
type VillagerLocationConfig struct {
	Min int `json:"min"`
	Max int `json:"max"`
}

// VillagerData is the parsed villagers.json content.
type VillagerData struct {
	Lines     []string                          `json:"lines"`
	Locations map[string]VillagerLocationConfig `json:"locations"`
}

// LoadVillagerData reads and validates the villager data file. Malformed data
// returns an error so callers can log and skip villager spawning.
func LoadVillagerData(fsys fs.FS, path string) (VillagerData, error) {
	raw, err := fs.ReadFile(fsys, path)
	if err != nil {
		return VillagerData{}, err
	}
	var data VillagerData
	if err := json.Unmarshal(raw, &data); err != nil {
		return VillagerData{}, err
	}
	if len(data.Lines) == 0 {
		return VillagerData{}, fmt.Errorf("villager data: lines must not be empty")
	}
	for location, cfg := range data.Locations {
		if err := validateVillagerLocation(location, cfg); err != nil {
			return VillagerData{}, err
		}
	}
	return data, nil
}

func validateVillagerLocation(location string, cfg VillagerLocationConfig) error {
	if cfg.Min < 0 || cfg.Max < cfg.Min {
		return fmt.Errorf("villager data %q: invalid count range %d..%d", location, cfg.Min, cfg.Max)
	}
	return nil
}

// LocationConfig returns the spawn config for a location, or false when the
// location has no random villagers.
func (d VillagerData) LocationConfig(location string) (VillagerLocationConfig, bool) {
	cfg, ok := d.Locations[location]
	return cfg, ok
}

// VillagerSeed returns the deterministic random seed for a location, so tests
// repeat the same spawn picks.
func VillagerSeed(location string) int64 {
	h := fnv.New64a()
	_, _ = h.Write([]byte(location))
	return int64(h.Sum64())
}

// PickVillagerSpawns selects 0..max distinct map markers for the location in
// a deterministic order for the given seed. It returns nil when the location
// has no config or the map has no allowed markers.
func PickVillagerSpawns(
	data VillagerData,
	location string,
	markers []VillagerSpawnPoint,
	seed int64,
) []VillagerSpawnPoint {
	cfg, ok := data.LocationConfig(location)
	if !ok || len(markers) == 0 {
		return nil
	}
	maxCount := cfg.Max
	if maxCount > len(markers) {
		maxCount = len(markers)
	}
	count := cfg.Min
	rng := rand.New(rand.NewSource(seed))
	if maxCount > cfg.Min {
		count += rng.Intn(maxCount - cfg.Min + 1)
	}
	if count > len(markers) {
		count = len(markers)
	}
	if count <= 0 {
		return nil
	}
	order := rng.Perm(len(markers))
	picked := make([]VillagerSpawnPoint, 0, count)
	for _, idx := range order[:count] {
		picked = append(picked, markers[idx])
	}
	return picked
}
