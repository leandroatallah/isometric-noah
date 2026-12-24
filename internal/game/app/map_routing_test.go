package gamesetup

import (
	"image"
	"os"
	"path/filepath"
	"strings"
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
	if len(npcs) != 0 {
		t.Errorf("NPCs = %+v; want none (owned farm roster is session-spawned)", npcs)
	}
	for _, want := range []struct {
		name string
		x, y int
	}{
		{name: "farm_dog", x: 8117, y: 2000},
		{name: "farm_cow", x: 8440, y: 1664},
	} {
		if x, y, ok := tm.GetSpawnPointPosition(want.name); !ok || x != want.x || y != want.y {
			t.Errorf("hub spawn %q = (%d,%d,%v); want (%d,%d,true)",
				want.name, x, y, ok, want.x, want.y)
		}
	}
	items := tm.GetItemsPositionID()
	counts := map[string]int{}
	for _, it := range items {
		counts[it.ItemType]++
	}
	if len(items) != 13 || counts["TREE"] != 8 || counts["ROCK"] != 5 {
		t.Errorf("items = %d (%v); want 13 (8 TREE + 5 ROCK)", len(items), counts)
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
	if !forestExit.RequiresArkComplete {
		t.Error("hub forest exit must require Ark completion")
	}
	if forestExit.LockedPrompt != "Complete the Ark first" {
		t.Errorf("forest exit locked_prompt = %q; want Complete the Ark first", forestExit.LockedPrompt)
	}
	arkExit, ok := exits[world.LocationArkSite]
	if !ok {
		t.Fatal("hub has no exit to ark_site")
	}
	if arkExit.TargetSpawn != "from_hub" {
		t.Errorf("ark exit target_spawn = %q; want from_hub", arkExit.TargetSpawn)
	}
	if arkExit.RequiresArkComplete {
		t.Error("hub Ark-site exit must stay open")
	}

	landmarks := tm.GetLandmarks()
	var house bool
	for _, lm := range landmarks {
		if lm.Type == "house" && lm.ID == "house" {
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

func TestArkSiteMapAuthorsArkLandmark(t *testing.T) {
	tm := loadWorldMap(t, arkMapPath)
	var ark *tilemap.LandmarkPoint
	for i := range tm.GetLandmarks() {
		lm := tm.GetLandmarks()[i]
		if lm.ID == "ark" && lm.Type == "ark" {
			ark = &lm
			break
		}
	}
	if ark == nil {
		t.Fatalf("ark-site landmarks = %+v; want ark landmark", tm.GetLandmarks())
	}
	if ark.X != 1536 || ark.Y != 256 || ark.Width != 512 || ark.Height != 256 {
		t.Errorf("ark landmark rect = (%d,%d,%d,%d); want (1536,256,512,256)",
			ark.X, ark.Y, ark.Width, ark.Height)
	}
	if ark.Properties["body_id"] != "ark" || ark.Properties["landmark_type"] != "ark" {
		t.Errorf("ark landmark properties = %v; want body_id/landmark_type ark", ark.Properties)
	}
}

func TestForestMapAuthorsTutorialDogAndCowAndHubKeepsCow(t *testing.T) {
	forest := loadWorldMap(t, forestMapPath)
	animals := forest.GetAnimals()
	if len(animals) != 2 {
		t.Fatalf("forest Animals = %+v; want dog and cow markers", animals)
	}
	byID := map[string]tilemap.MarkerPoint{}
	for _, marker := range animals {
		byID[marker.ID] = marker
	}
	dog, ok := byID["dog_0"]
	if !ok || dog.X != 6400 || dog.Y != 704 {
		t.Errorf("forest dog marker = %+v ok=%v; want dog_0 at (6400,704)", dog, ok)
	}
	wantProps := map[string]string{
		"body_id":       "dog_0",
		"animal_type":   "DOG",
		"behaviour":     "docile",
		"use":           "companion",
		"taming_rule":   "automatic",
		"wander_radius": "96",
	}
	for key, want := range wantProps {
		if got := dog.Properties[key]; got != want {
			t.Errorf("forest dog property %s = %q; want %q", key, got, want)
		}
	}
	cow, ok := byID["cow_0"]
	if !ok || cow.X != 3600 || cow.Y != 900 {
		t.Errorf("forest cow marker = %+v ok=%v; want cow_0 at (3600,900)", cow, ok)
	}
	wantCow := map[string]string{
		"body_id":          "cow_0",
		"animal_type":      "COW",
		"behaviour":        "skittish",
		"use":              "mount",
		"taming_rule":      "call",
		"call_steps":       "call_1,call_2,call_3",
		"awareness_radius": "320",
		"interact_radius":  "200",
		"spook_radius":     "80",
		"reset_x":          "3600",
		"reset_y":          "900",
	}
	for key, want := range wantCow {
		if got := cow.Properties[key]; got != want {
			t.Errorf("forest cow property %s = %q; want %q", key, got, want)
		}
	}

	hub := loadWorldMap(t, hubMapPath)
	if got := hub.GetAnimals(); len(got) != 0 {
		t.Errorf("hub Animals = %+v; want none (owned animals are session-spawned)", got)
	}
	var forestHubExit *tilemap.ExitPoint
	for i := range forest.GetExits() {
		ex := forest.GetExits()[i]
		if world.Location(ex.TargetLocation) == world.LocationHub {
			forestHubExit = &ex
			break
		}
	}
	if forestHubExit == nil {
		t.Fatal("forest has no exit to hub")
	}
	if forestHubExit.LockedPrompt != "Ride the cow home" {
		t.Errorf("forest hub exit locked_prompt = %q; want Ride the cow home", forestHubExit.LockedPrompt)
	}
	npcs := hub.GetNpcsPositionID()
	if len(npcs) != 0 {
		t.Errorf("hub NPCs = %+v; want none (decorative COW removed)", npcs)
	}
	if !hub.HasSpawnPoint("farm_dog") || !hub.HasSpawnPoint("farm_cow") {
		t.Errorf("hub farm spawn points missing: dog=%v cow=%v",
			hub.HasSpawnPoint("farm_dog"), hub.HasSpawnPoint("farm_cow"))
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
		seenExitIDs := map[string]bool{}
		for _, ex := range exits {
			if ex.ID == "" {
				t.Errorf("phase %d has exit with empty ID", phaseID)
			} else if seenExitIDs[ex.ID] {
				t.Errorf("phase %d has duplicate exit ID %q", phaseID, ex.ID)
			}
			seenExitIDs[ex.ID] = true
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

func TestAssembledMapsAuthorRequiredMarkersAndWalkablePositions(t *testing.T) {
	type anchor struct {
		label string
		x, y  int
	}
	obstacleRects := func(tm *tilemap.Tilemap) []image.Rectangle {
		t.Helper()
		var rects []image.Rectangle
		for _, layer := range tm.Layers {
			if layer == nil || layer.Type != "objectgroup" ||
				!strings.Contains(strings.ToLower(layer.Name), "obstacle") {
				continue
			}
			for _, obj := range layer.Objects {
				if obj == nil {
					continue
				}
				obstacle := tm.NewObstacleRect(obj, "OBSTACLE", true)
				rects = append(rects, obstacle.CollisionPosition()...)
			}
		}
		return rects
	}
	checkAnchors := func(t *testing.T, mapName string, tm *tilemap.Tilemap, anchors []anchor) {
		t.Helper()
		obstacles := obstacleRects(tm)
		worldW := tm.Width * tm.Tilewidth
		worldH := tm.Height * tm.Tileheight
		for _, a := range anchors {
			if a.x < 0 || a.x >= worldW || a.y < 0 || a.y >= worldH {
				t.Errorf("%s %s anchor (%d,%d) outside bounds %dx%d",
					mapName, a.label, a.x, a.y, worldW, worldH)
			}
			pt := image.Pt(a.x, a.y)
			for _, rect := range obstacles {
				if pt.In(rect) {
					t.Errorf("%s %s anchor (%d,%d) inside obstacle rect %v",
						mapName, a.label, a.x, a.y, rect)
				}
			}
		}
	}
	checkFloorPoint := func(t *testing.T, mapName string, tm *tilemap.Tilemap, label string, x, y int) {
		t.Helper()
		floor, ok := tm.FindLayerByName("Floor")
		if !ok || floor == nil || floor.Type != "tilelayer" {
			t.Errorf("%s has no Floor tile layer for %s", mapName, label)
			return
		}
		col := x / tm.Tilewidth
		row := y / tm.Tileheight
		if col < 0 || row < 0 || col >= floor.Width || row >= floor.Height {
			t.Errorf("%s %s (%d,%d) outside Floor tiles", mapName, label, x, y)
			return
		}
		idx := row*floor.Width + col
		if idx < 0 || idx >= len(floor.Data) || floor.Data[idx] == 0 {
			t.Errorf("%s %s (%d,%d) is not on a Floor tile", mapName, label, x, y)
		}
	}
	checkUnique := func(t *testing.T, mapName, kind string, ids []string) {
		t.Helper()
		seen := map[string]bool{}
		for _, id := range ids {
			if id == "" {
				t.Errorf("%s has %s with empty ID", mapName, kind)
				continue
			}
			if seen[id] {
				t.Errorf("%s has duplicate %s ID %q", mapName, kind, id)
			}
			seen[id] = true
		}
	}

	hub := loadWorldMap(t, hubMapPath)
	{
		var anchors []anchor
		if x, y, ok := hub.GetPlayerStartPosition(); !ok {
			t.Error("hub has no PlayerStart")
		} else {
			anchors = append(anchors, anchor{"PlayerStart", x, y})
		}
		spawns := hub.GetSpawnPoints()
		spawnNames := make([]string, 0, len(spawns))
		spawnBy := map[string]tilemap.SpawnPoint{}
		for _, sp := range spawns {
			spawnNames = append(spawnNames, sp.Name)
			spawnBy[sp.Name] = sp
			anchors = append(anchors, anchor{"spawn " + sp.Name, sp.X, sp.Y})
		}
		checkUnique(t, "hub", "spawn", spawnNames)
		npcSpawns := hub.GetNpcSpawnPoints()
		if len(npcSpawns) < 2 {
			t.Errorf("hub NpcSpawns markers = %d; want at least 2", len(npcSpawns))
		}
		for _, m := range npcSpawns {
			anchors = append(anchors, anchor{"npc spawn " + m.ID, m.X, m.Y})
			checkFloorPoint(t, "hub", hub, "npc spawn "+m.ID, m.X, m.Y)
		}
		for _, want := range []string{"hub_from_forest", "hub_from_ark_site", "farm_dog", "farm_cow"} {
			if _, ok := spawnBy[want]; !ok {
				t.Errorf("hub missing required spawn %q", want)
			}
		}

		exits := hub.GetExits()
		exitIDs := make([]string, 0, len(exits))
		exitsByTarget := map[world.Location]tilemap.ExitPoint{}
		for _, ex := range exits {
			exitIDs = append(exitIDs, ex.ID)
			exitsByTarget[world.Location(ex.TargetLocation)] = ex
			anchors = append(anchors, anchor{"exit " + ex.ID, ex.X, ex.Y})
		}
		checkUnique(t, "hub", "exit", exitIDs)
		forestExit, ok := exitsByTarget[world.LocationForest]
		if !ok {
			t.Error("hub missing forest exit")
		} else {
			if forestExit.TargetSpawn != "from_hub" ||
				!forestExit.RequiresArkComplete ||
				forestExit.LockedPrompt != "Complete the Ark first" {
				t.Errorf("hub forest exit = %+v; want from_hub, Ark-gated, prompt Complete the Ark first", forestExit)
			}
		}
		arkExit, ok := exitsByTarget[world.LocationArkSite]
		if !ok {
			t.Error("hub missing Ark-site exit")
		} else if arkExit.TargetSpawn != "from_hub" || arkExit.RequiresArkComplete {
			t.Errorf("hub Ark-site exit = %+v; want open from_hub exit", arkExit)
		}

		landmarks := hub.GetLandmarks()
		landmarkIDs := make([]string, 0, len(landmarks))
		houseFound := false
		for _, lm := range landmarks {
			landmarkIDs = append(landmarkIDs, lm.ID)
			anchors = append(anchors, anchor{"landmark " + lm.ID, lm.X, lm.Y})
			if lm.ID == "house" && lm.Type == "house" {
				houseFound = true
			}
		}
		checkUnique(t, "hub", "landmark", landmarkIDs)
		if !houseFound {
			t.Errorf("hub landmarks = %+v; want house landmark", landmarks)
		}

		counts := map[string]int{}
		for _, item := range hub.GetItemsPositionID() {
			counts[item.ItemType]++
		}
		if counts["TREE"] != 8 || counts["ROCK"] != 5 {
			t.Errorf("hub harvestable items = %v; want 8 TREE + 5 ROCK", counts)
		}
		checkAnchors(t, "hub", hub, anchors)
	}

	forest := loadWorldMap(t, forestMapPath)
	{
		var anchors []anchor
		if x, y, ok := forest.GetPlayerStartPosition(); !ok {
			t.Error("forest has no PlayerStart")
		} else {
			anchors = append(anchors, anchor{"PlayerStart", x, y})
		}
		spawns := forest.GetSpawnPoints()
		spawnNames := make([]string, 0, len(spawns))
		spawnBy := map[string]tilemap.SpawnPoint{}
		for _, sp := range spawns {
			spawnNames = append(spawnNames, sp.Name)
			spawnBy[sp.Name] = sp
			anchors = append(anchors, anchor{"spawn " + sp.Name, sp.X, sp.Y})
		}
		checkUnique(t, "forest", "spawn", spawnNames)
		if got := forest.GetNpcSpawnPoints(); len(got) != 0 {
			t.Errorf("forest NpcSpawns markers = %d; want none", len(got))
		}
		if _, ok := spawnBy["from_hub"]; !ok {
			t.Error("forest missing required spawn from_hub")
		}

		exits := forest.GetExits()
		exitIDs := make([]string, 0, len(exits))
		hubExitFound := false
		for _, ex := range exits {
			exitIDs = append(exitIDs, ex.ID)
			anchors = append(anchors, anchor{"exit " + ex.ID, ex.X, ex.Y})
			if world.Location(ex.TargetLocation) == world.LocationHub {
				hubExitFound = true
				if ex.TargetSpawn != "hub_from_forest" ||
					ex.LockedPrompt != "Ride the cow home" {
					t.Errorf("forest hub exit = %+v; want hub_from_forest and prompt Ride the cow home", ex)
				}
			}
		}
		checkUnique(t, "forest", "exit", exitIDs)
		if !hubExitFound {
			t.Error("forest missing return exit to hub")
		}

		animals := forest.GetAnimals()
		animalIDs := make([]string, 0, len(animals))
		animalByID := map[string]tilemap.MarkerPoint{}
		for _, marker := range animals {
			animalIDs = append(animalIDs, marker.ID)
			animalByID[marker.ID] = marker
			anchors = append(anchors, anchor{"animal " + marker.ID, marker.X, marker.Y})
		}
		checkUnique(t, "forest", "animal", animalIDs)
		if dog, ok := animalByID[world.DogCompanionID]; !ok {
			t.Error("forest missing dog_0 animal marker")
		} else if dog.X != 6400 || dog.Y != 704 {
			t.Errorf("forest dog_0 = (%d,%d); want (6400,704)", dog.X, dog.Y)
		}
		if cow, ok := animalByID[world.CowMountID]; !ok {
			t.Error("forest missing cow_0 animal marker")
		} else if cow.X != 3600 || cow.Y != 900 ||
			cow.Properties["reset_x"] != "3600" || cow.Properties["reset_y"] != "900" {
			t.Errorf("forest cow_0 = (%d,%d,%v); want (3600,900) with matching reset",
				cow.X, cow.Y, cow.Properties)
		}
		checkAnchors(t, "forest", forest, anchors)
	}

	ark := loadWorldMap(t, arkMapPath)
	{
		var anchors []anchor
		if x, y, ok := ark.GetPlayerStartPosition(); !ok {
			t.Error("ark-site has no PlayerStart")
		} else {
			anchors = append(anchors, anchor{"PlayerStart", x, y})
		}
		spawns := ark.GetSpawnPoints()
		spawnNames := make([]string, 0, len(spawns))
		spawnBy := map[string]tilemap.SpawnPoint{}
		for _, sp := range spawns {
			spawnNames = append(spawnNames, sp.Name)
			spawnBy[sp.Name] = sp
			anchors = append(anchors, anchor{"spawn " + sp.Name, sp.X, sp.Y})
		}
		checkUnique(t, "ark-site", "spawn", spawnNames)
		npcSpawns := ark.GetNpcSpawnPoints()
		if len(npcSpawns) < 2 {
			t.Errorf("ark-site NpcSpawns markers = %d; want at least 2", len(npcSpawns))
		}
		for _, m := range npcSpawns {
			anchors = append(anchors, anchor{"npc spawn " + m.ID, m.X, m.Y})
			checkFloorPoint(t, "ark-site", ark, "npc spawn "+m.ID, m.X, m.Y)
		}
		if _, ok := spawnBy["from_hub"]; !ok {
			t.Error("ark-site missing required spawn from_hub")
		}

		exits := ark.GetExits()
		exitIDs := make([]string, 0, len(exits))
		hubExitFound := false
		for _, ex := range exits {
			exitIDs = append(exitIDs, ex.ID)
			anchors = append(anchors, anchor{"exit " + ex.ID, ex.X, ex.Y})
			if world.Location(ex.TargetLocation) == world.LocationHub {
				hubExitFound = true
				if ex.TargetSpawn != "hub_from_ark_site" {
					t.Errorf("ark-site hub exit = %+v; want hub_from_ark_site", ex)
				}
			}
		}
		checkUnique(t, "ark-site", "exit", exitIDs)
		if !hubExitFound {
			t.Error("ark-site missing return exit to hub")
		}

		landmarks := ark.GetLandmarks()
		landmarkIDs := make([]string, 0, len(landmarks))
		arkFound := false
		for _, lm := range landmarks {
			landmarkIDs = append(landmarkIDs, lm.ID)
			anchors = append(anchors, anchor{"landmark " + lm.ID, lm.X, lm.Y})
			if lm.ID == "ark" && lm.Type == "ark" {
				arkFound = true
			}
		}
		checkUnique(t, "ark-site", "landmark", landmarkIDs)
		if !arkFound {
			t.Errorf("ark-site landmarks = %+v; want ark landmark", landmarks)
		}
		if got := ark.GetAnimals(); len(got) != 0 {
			t.Errorf("ark-site animals = %+v; want none", got)
		}
		checkAnchors(t, "ark-site", ark, anchors)
	}
}
