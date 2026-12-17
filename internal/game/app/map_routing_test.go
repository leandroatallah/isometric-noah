package gamesetup

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/boilerplate/ebiten-template/internal/engine/render/tilemap"
	"github.com/boilerplate/ebiten-template/internal/engine/scene/phases"
	scenestypes "github.com/boilerplate/ebiten-template/internal/game/scenes/types"
	"github.com/boilerplate/ebiten-template/internal/game/world"
	phaseskit "github.com/boilerplate/ebiten-template/internal/kit/scenes/phases"
)

const (
	hubMapPath    = "assets/tilemap/kenney-isometric-farm/kenney-isometric-farm.tmj"
	forestMapPath = "assets/tilemap/noah-forest/noah-forest.tmj"
	arkMapPath    = "assets/tilemap/noah-ark-site/noah-ark-site.tmj"
)

func appRepoRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("could not find go.mod")
		}
		dir = parent
	}
}

func phasesByID(t *testing.T) map[int]phases.Phase {
	t.Helper()
	out := map[int]phases.Phase{}
	for _, p := range GetPhases() {
		out[p.ID] = p
	}
	return out
}

func TestGetPhasesIncludesHubForestAndArkSite(t *testing.T) {
	byID := phasesByID(t)
	want := map[int]struct {
		mapPath string
		name    string
	}{
		world.PhaseHub:     {mapPath: hubMapPath, name: "hub"},
		world.PhaseForest:  {mapPath: forestMapPath, name: "forest"},
		world.PhaseArkSite: {mapPath: arkMapPath, name: "ark_site"},
	}
	for _, loc := range []world.Location{
		world.LocationHub, world.LocationForest, world.LocationArkSite,
	} {
		phaseID, ok := world.PhaseIDForLocation(loc)
		if !ok {
			t.Fatalf("PhaseIDForLocation(%q) not found", loc)
		}
		phase, ok := byID[phaseID]
		if !ok {
			t.Fatalf("phase %d (%s) missing from GetPhases", phaseID, loc)
		}
		expected := want[phaseID]
		if phase.TilemapPath != expected.mapPath {
			t.Errorf("phase %d map = %q; want %q", phaseID, phase.TilemapPath, expected.mapPath)
		}
		if phase.Genre != phaseskit.GenreIsometric {
			t.Errorf("phase %d genre = %v; want isometric", phaseID, phase.Genre)
		}
		if phase.SceneType != scenestypes.SceneIsometricPhase {
			t.Errorf("phase %d scene type = %v; want isometric phase", phaseID, phase.SceneType)
		}
		if phase.GoalType != phases.NoGoalType {
			t.Errorf("phase %d goal = %q; want no goal", phaseID, phase.GoalType)
		}
	}
}

func loadWorldMap(t *testing.T, path string) *tilemap.Tilemap {
	t.Helper()
	tm, err := tilemap.LoadTilemap(os.DirFS(appRepoRoot(t)), path)
	if err != nil {
		t.Fatalf("LoadTilemap(%s): %v", path, err)
	}
	return tm
}

func TestHubMapKeepsSandboxAndAddsRoutingData(t *testing.T) {
	tm := loadWorldMap(t, hubMapPath)
	if tm.Orientation != "isometric" {
		t.Errorf("orientation = %q; want isometric", tm.Orientation)
	}
	if tm.Tilewidth != 256 || tm.Tileheight != 128 {
		t.Errorf("tile size = %dx%d; want 256x128", tm.Tilewidth, tm.Tileheight)
	}
	if x, y, ok := tm.GetPlayerStartPosition(); !ok || x != 8048 || y != 2112 {
		t.Errorf("PlayerStart = (%d,%d,%v); want (8048,2112,true)", x, y, ok)
	}

	npcs := tm.GetNpcsPositionID()
	if len(npcs) != 1 || npcs[0].NpcType != "COW" {
		t.Errorf("NPCs = %+v; want only COW", npcs)
	}
	items := tm.GetItemsPositionID()
	counts := map[string]int{}
	for _, it := range items {
		counts[it.ItemType]++
	}
	if len(items) != 16 || counts["TREE"] != 12 || counts["ROCK"] != 4 {
		t.Errorf("items = %d (%v); want 16 (12 TREE + 4 ROCK)", len(items), counts)
	}

	spawns := tm.GetSpawnPoints()
	spawnNames := map[string]bool{}
	for _, s := range spawns {
		spawnNames[s.Name] = true
	}
	for _, want := range []string{"hub_from_forest", "hub_from_ark_site"} {
		if !spawnNames[want] {
			t.Errorf("hub missing spawn point %q", want)
		}
	}

	exits := map[world.Location]tilemap.ExitPoint{}
	for _, ex := range tm.GetExits() {
		exits[world.Location(ex.TargetLocation)] = ex
	}
	forestExit, ok := exits[world.LocationForest]
	if !ok {
		t.Fatal("hub has no exit to forest")
	}
	if forestExit.TargetSpawn != "from_hub" {
		t.Errorf("forest exit target_spawn = %q; want from_hub", forestExit.TargetSpawn)
	}
	arkExit, ok := exits[world.LocationArkSite]
	if !ok {
		t.Fatal("hub has no exit to ark_site")
	}
	if arkExit.TargetSpawn != "from_hub" {
		t.Errorf("ark exit target_spawn = %q; want from_hub", arkExit.TargetSpawn)
	}

	landmarks := tm.GetLandmarks()
	var house bool
	for _, lm := range landmarks {
		if lm.Type == "house" || lm.ID == "house" {
			house = true
		}
	}
	if !house {
		t.Errorf("hub landmarks = %+v; want house landmark", landmarks)
	}
}

func TestStubMapsLoadWithOwnTilesetsAndReturnRoutes(t *testing.T) {
	tests := []struct {
		name     string
		path     string
		hubSpawn string
		phaseID  int
	}{
		{name: "forest", path: forestMapPath, hubSpawn: "hub_from_forest", phaseID: world.PhaseForest},
		{name: "ark_site", path: arkMapPath, hubSpawn: "hub_from_ark_site", phaseID: world.PhaseArkSite},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tm := loadWorldMap(t, tc.path)
			if tm.Orientation != "isometric" {
				t.Errorf("orientation = %q; want isometric", tm.Orientation)
			}
			if tm.Tilewidth != 256 || tm.Tileheight != 128 {
				t.Errorf("tile size = %dx%d; want 256x128", tm.Tilewidth, tm.Tileheight)
			}
			if len(tm.Tilesets) == 0 {
				t.Fatal("no tilesets loaded")
			}
			if tm.Tilesets[0].Source != "Sample.tsx" {
				t.Errorf("tileset source = %q; want local Sample.tsx", tm.Tilesets[0].Source)
			}
			if _, _, ok := tm.GetPlayerStartPosition(); !ok {
				t.Error("stub map has no PlayerStart")
			}
			if !tm.HasSpawnPoint("from_hub") {
				t.Error("stub map has no from_hub SpawnPoint")
			}
			var hubExit *tilemap.ExitPoint
			for i := range tm.GetExits() {
				ex := tm.GetExits()[i]
				if world.Location(ex.TargetLocation) == world.LocationHub {
					hubExit = &ex
					break
				}
			}
			if hubExit == nil {
				t.Fatal("stub map has no return exit to hub")
			}
			if hubExit.TargetSpawn != tc.hubSpawn {
				t.Errorf("return exit target_spawn = %q; want %q", hubExit.TargetSpawn, tc.hubSpawn)
			}
		})
	}
}

func TestAllMapExitsResolveOnTargetMaps(t *testing.T) {
	byID := phasesByID(t)
	maps := map[int]*tilemap.Tilemap{}
	for _, id := range []int{world.PhaseHub, world.PhaseForest, world.PhaseArkSite} {
		phase, ok := byID[id]
		if !ok {
			t.Fatalf("phase %d missing", id)
		}
		maps[id] = loadWorldMap(t, phase.TilemapPath)
	}

	for _, phaseID := range []int{world.PhaseHub, world.PhaseForest, world.PhaseArkSite} {
		source := maps[phaseID]
		exits := source.GetExits()
		if len(exits) == 0 {
			t.Errorf("phase %d map has no Exits", phaseID)
			continue
		}
		for _, ex := range exits {
			targetLoc := world.Location(ex.TargetLocation)
			targetPhaseID, ok := world.PhaseIDForLocation(targetLoc)
			if !ok {
				t.Errorf("phase %d exit %q targets unknown location %q", phaseID, ex.ID, ex.TargetLocation)
				continue
			}
			targetMap := maps[targetPhaseID]
			if ex.TargetSpawn != "" && !targetMap.HasSpawnPoint(ex.TargetSpawn) {
				t.Errorf("phase %d exit %q targets spawn %q missing on phase %d map",
					phaseID, ex.ID, ex.TargetSpawn, targetPhaseID)
			}
			if _, _, ok := targetMap.ResolveSpawnPosition(ex.TargetSpawn); !ok {
				t.Errorf("phase %d exit %q spawn %q does not resolve on phase %d map",
					phaseID, ex.ID, ex.TargetSpawn, targetPhaseID)
			}
		}
	}
}
