package gamesetup

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"

	"github.com/boilerplate/ebiten-template/internal/engine/entity/items"
	"github.com/boilerplate/ebiten-template/internal/engine/render/tilemap"
	"github.com/boilerplate/ebiten-template/internal/game/entity/actors/animals"
	gamenpcs "github.com/boilerplate/ebiten-template/internal/game/entity/actors/npcs"
	gameitems "github.com/boilerplate/ebiten-template/internal/game/entity/items"
	"github.com/boilerplate/ebiten-template/internal/game/world"
)

const checkpointsPath = "assets/data/checkpoints.json"

// checkpointMaps maps the map names used in checkpoints.json to locations.
//
//nolint:gochecknoglobals // immutable lookup table
var checkpointMaps = map[string]world.Location{
	"farm":     world.LocationHub,
	"forest":   world.LocationForest,
	"ark_site": world.LocationArkSite,
}

// checkpoint is one named debug start from checkpoints.json.
type checkpoint struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Map  string `json:"map"`
	// Near is the body_id of an animal, barrier, or landmark on Map. Empty
	// starts at PlayerStart.
	Near string `json:"near"`
	// Offset is the [x, y] distance from Near in world pixels.
	Offset []int `json:"offset"`
	// AtFarm lists the animals already brought home.
	AtFarm []string `json:"at_farm"`
	// Active is the animal following Noah or being ridden.
	Active string `json:"active"`
}

func loadCheckpoints(assets fs.FS) ([]checkpoint, error) {
	data, err := fs.ReadFile(assets, checkpointsPath)
	if err != nil {
		return nil, err
	}
	checkpoints, err := parseCheckpoints(data)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", checkpointsPath, err)
	}
	return checkpoints, nil
}

// parseCheckpoints checks everything that does not need the maps.
func parseCheckpoints(data []byte) ([]checkpoint, error) {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	var checkpoints []checkpoint
	if err := dec.Decode(&checkpoints); err != nil {
		return nil, err
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return nil, errors.New("unexpected data after the checkpoint list")
	}
	seen := make(map[string]bool, len(checkpoints))
	for i, cp := range checkpoints {
		if cp.ID == "" {
			return nil, fmt.Errorf("checkpoint %d: missing id", i)
		}
		if seen[cp.ID] {
			return nil, fmt.Errorf("checkpoint %q: duplicate id", cp.ID)
		}
		seen[cp.ID] = true
		if cp.Name == "" {
			return nil, fmt.Errorf("checkpoint %q: missing name", cp.ID)
		}
		if _, ok := checkpointMaps[cp.Map]; !ok {
			return nil, fmt.Errorf("checkpoint %q: unknown map %q", cp.ID, cp.Map)
		}
		if cp.Offset != nil && len(cp.Offset) != 2 {
			return nil, fmt.Errorf("checkpoint %q: offset must be [x, y]", cp.ID)
		}
		if cp.Offset != nil && cp.Near == "" {
			return nil, fmt.Errorf("checkpoint %q: offset needs near", cp.ID)
		}
	}
	return checkpoints, nil
}

// checkpointMapCache loads the location maps on first use and keeps them,
// because parsing a map is slow enough to notice.
type checkpointMapCache struct {
	assets fs.FS
	phases world.PhaseLookup
	loaded map[world.Location]*tilemap.Tilemap
}

func newCheckpointMapCache(assets fs.FS, lookup world.PhaseLookup) *checkpointMapCache {
	return &checkpointMapCache{assets: assets, phases: lookup, loaded: make(map[world.Location]*tilemap.Tilemap)}
}

func (c *checkpointMapCache) get(loc world.Location) (*tilemap.Tilemap, error) {
	if tm, ok := c.loaded[loc]; ok {
		return tm, nil
	}
	id, ok := world.PhaseIDForLocation(loc)
	if !ok {
		return nil, fmt.Errorf("unknown location %q", loc)
	}
	phase, err := c.phases.GetPhase(id)
	if err != nil {
		return nil, err
	}
	tm, err := tilemap.LoadTilemap(c.assets, phase.TilemapPath)
	if err != nil {
		return nil, fmt.Errorf("load %q: %w", phase.TilemapPath, err)
	}
	c.loaded[loc] = tm
	return tm, nil
}

// applyCheckpoint brings a fresh session to the checkpoint state using the
// normal capture, activation, and homing rules.
func applyCheckpoint(cp checkpoint, maps *checkpointMapCache, s *world.Session) error {
	mapLoc := checkpointMaps[cp.Map]
	tm, err := maps.get(mapLoc)
	if err != nil {
		return err
	}

	for _, id := range cp.AtFarm {
		spec, err := findCheckpointAnimal(id, mapLoc, maps)
		if err != nil {
			return fmt.Errorf("at_farm: %w", err)
		}
		if err := captureForCheckpoint(s, spec); err != nil {
			return fmt.Errorf("at_farm: %w", err)
		}
		// The cow only comes home when ridden, and the dog tutorial needs an
		// activated dog.
		if spec.Use.Usable() && !s.ActivateAnimal(spec.ID, spec.Location) {
			return fmt.Errorf("at_farm: cannot activate %q", id)
		}
		s.HomeAtFarm()
	}

	x, y, err := checkpointStart(cp, tm)
	if err != nil {
		return err
	}
	startLoc := world.LocationAt(tm, x, y, mapLoc)

	if cp.Active != "" {
		if startLoc == world.LocationHub {
			return fmt.Errorf("active %q: a start in the farm area sends it home", cp.Active)
		}
		spec, err := findCheckpointAnimal(cp.Active, mapLoc, maps)
		if err != nil {
			return fmt.Errorf("active: %w", err)
		}
		// An animal already at the farm is picked up from there.
		animalLoc := string(world.LocationHub)
		if !s.AnimalHomed(spec.ID) {
			if err := captureForCheckpoint(s, spec); err != nil {
				return fmt.Errorf("active: %w", err)
			}
			animalLoc = spec.Location
		}
		s.SetCurrentLocation(world.Location(animalLoc))
		if !s.ActivateAnimal(spec.ID, animalLoc) {
			return fmt.Errorf("active: %q cannot follow Noah or be ridden", cp.Active)
		}
	}

	if spec, ok := animalOnMap(cp.Near, mapLoc, tm); ok && !s.AnimalCaptured(spec.ID) &&
		!s.WildAnimalUnlocked(animals.SpeciesID(spec.Kind), world.Location(spec.Location)) {
		return fmt.Errorf("near %q: the wild animal does not appear until the dog is home", cp.Near)
	}

	s.SetCurrentLocation(startLoc)
	s.SetPendingStart(x, y)
	return nil
}

func captureForCheckpoint(s *world.Session, spec gamenpcs.MapAnimalSpec) error {
	s.SetCurrentLocation(world.Location(spec.Location))
	if !s.CaptureAnimal(spec.ID, spec.Use, spec.Location) {
		return fmt.Errorf("cannot capture %q; is it listed twice?", spec.ID)
	}
	return nil
}

// checkpointStart resolves the start position (left edge and foot line).
func checkpointStart(cp checkpoint, tm *tilemap.Tilemap) (x, y int, err error) {
	if cp.Near == "" {
		x, y, ok := tm.GetPlayerStartPosition()
		if !ok {
			return 0, 0, fmt.Errorf("map %q has no PlayerStart", cp.Map)
		}
		return x, y, nil
	}
	x, y, ok := checkpointAnchor(cp.Near, tm)
	if !ok {
		return 0, 0, fmt.Errorf("near %q: no such animal, barrier, or landmark on map %q", cp.Near, cp.Map)
	}
	if len(cp.Offset) == 2 {
		x += cp.Offset[0]
		y += cp.Offset[1]
	}
	return x, y, nil
}

func checkpointAnchor(id string, tm *tilemap.Tilemap) (x, y int, ok bool) {
	for _, marker := range tm.GetAnimals() {
		if marker.ID == id {
			return marker.X, marker.Y, true
		}
	}
	for _, item := range tm.GetItemsPositionID() {
		if item.BodyID == id && items.ItemType(item.ItemType) == gameitems.BarrierType {
			return item.X, item.Y, true
		}
	}
	for _, lm := range tm.GetLandmarks() {
		if lm.ID == id {
			return lm.X + lm.Width/2, lm.Y + lm.Height/2, true
		}
	}
	return 0, 0, false
}

// findCheckpointAnimal looks on the checkpoint's own map first, because an
// animal can be placed on more than one map.
func findCheckpointAnimal(
	id string,
	first world.Location,
	maps *checkpointMapCache,
) (gamenpcs.MapAnimalSpec, error) {
	for _, loc := range []world.Location{first, world.LocationHub, world.LocationForest, world.LocationArkSite} {
		tm, err := maps.get(loc)
		if err != nil {
			return gamenpcs.MapAnimalSpec{}, err
		}
		if spec, ok := animalOnMap(id, loc, tm); ok {
			return spec, nil
		}
	}
	return gamenpcs.MapAnimalSpec{}, fmt.Errorf("unknown animal %q", id)
}

func animalOnMap(id string, mapLoc world.Location, tm *tilemap.Tilemap) (gamenpcs.MapAnimalSpec, bool) {
	for _, marker := range tm.GetAnimals() {
		if marker.ID == id {
			return gamenpcs.ParseMapAnimalMarker(marker, string(world.LocationAt(tm, marker.X, marker.Y, mapLoc)))
		}
	}
	return gamenpcs.MapAnimalSpec{}, false
}
