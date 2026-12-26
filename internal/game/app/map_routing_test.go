package gamesetup

import (
	"image"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/boilerplate/ebiten-template/internal/engine/render/tilemap"
	"github.com/boilerplate/ebiten-template/internal/engine/scene/phases"
	scenestypes "github.com/boilerplate/ebiten-template/internal/game/scenes/types"
	"github.com/boilerplate/ebiten-template/internal/game/world"
	phaseskit "github.com/boilerplate/ebiten-template/internal/kit/scenes/phases"
)

const (
	hubMapPath        = "assets/tilemap/kenney-isometric-farm/kenney-isometric-farm.tmj"
	deepForestMapPath = "assets/tilemap/noah-forest/noah-forest.tmj"
	arkMapPath        = "assets/tilemap/noah-ark-site/noah-ark-site.tmj"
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
		world.PhaseHub:        {mapPath: hubMapPath, name: "hub"},
		world.PhaseDeepForest: {mapPath: deepForestMapPath, name: "deep_forest"},
		world.PhaseArkSite:    {mapPath: arkMapPath, name: "ark_site"},
	}
	for _, loc := range []world.Location{
		world.LocationHub, world.LocationForest, world.LocationDeepForest, world.LocationArkSite,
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
		if loc == world.LocationDeepForest && phase.Name != "Deep Forest" {
			t.Errorf("F2 name = %q; want Deep Forest", phase.Name)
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
	if x, y, ok := tm.GetPlayerStartPosition(); !ok || x != 8048 || y != 3648 {
		t.Errorf("PlayerStart = (%d,%d,%v); want (8048,3648,true)", x, y, ok)
	}

	npcs := tm.GetNpcsPositionID()
	if len(npcs) != 0 {
		t.Errorf("NPCs = %+v; want none (owned farm roster is session-spawned)", npcs)
	}
	for _, want := range []struct {
		name string
		x, y int
	}{
		{name: "farm_dog", x: 8000, y: 2500},
		{name: "farm_cow", x: 8080, y: 2400},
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
	if len(items) != 67 || counts["TREE"] != 44 || counts["ROCK"] != 11 || counts["TREE_AREA"] != 11 ||
		counts["barrier"] != 1 {
		t.Errorf("items = %d (%v); want 67 (44 TREE + 11 ROCK + 11 TREE_AREA + 1 barrier)", len(items), counts)
	}

	spawns := tm.GetSpawnPoints()
	spawnNames := map[string]bool{}
	for _, s := range spawns {
		spawnNames[s.Name] = true
	}
	for _, want := range []string{"hub_from_forest", "hub_from_ark_site", "forest_from_hub", "ark_from_hub"} {
		if !spawnNames[want] {
			t.Errorf("hub missing spawn point %q", want)
		}
	}

	// The combined map connects its areas by walking, so the only exit leads to
	// the deep forest.
	if exits := tm.GetExits(); len(exits) != 1 || exits[0].TargetLocation != string(world.LocationDeepForest) ||
		exits[0].TargetSpawn != "from_forest" || exits[0].Prompt == "" || exits[0].RequiresArkComplete {
		t.Errorf("hub exits = %+v; want one open deep forest entrance with a prompt", exits)
	}

	areas := tm.GetCameraAreas()
	if len(areas) != 3 {
		t.Fatalf("hub camera areas = %+v; want farm, forest, ark_site", areas)
	}
	areaByID := map[string]tilemap.CameraArea{}
	for _, area := range areas {
		areaByID[area.ID] = area
	}
	if farm, ok := areaByID["farm"]; !ok || farm.X != 5632 || farm.Y != 2048 ||
		farm.Width != 5120 || farm.Height != 2688 {
		t.Errorf("farm camera area = %+v ok=%v; want (5632,2048,5120,2688)", farm, ok)
	}
	if forest, ok := areaByID["forest"]; !ok || forest.X != 5888 || forest.Y != 0 ||
		forest.Width != 7936 || forest.Height != 2048 {
		t.Errorf("forest camera area = %+v ok=%v; want (5888,0,7936,2048)", forest, ok)
	}
	if arkArea, ok := areaByID["ark_site"]; !ok || arkArea.X != 10752 || arkArea.Y != 2688 ||
		arkArea.Width != 4096 || arkArea.Height != 2048 {
		t.Errorf("ark camera area = %+v ok=%v; want (10752,2688,4096,2048)", arkArea, ok)
	}

	landmarks := tm.GetLandmarks()
	var house, arkSite bool
	for _, lm := range landmarks {
		if lm.Type == "house" && lm.ID == "house" {
			house = true
		}
		if lm.Type == "ark" && lm.ID == "ark" {
			arkSite = true
		}
	}
	if !house || !arkSite {
		t.Errorf("hub landmarks = %+v; want house and ark landmarks", landmarks)
	}
}

func TestStubMapsLoadWithOwnTilesetsAndReturnRoutes(t *testing.T) {
	tests := []struct {
		name        string
		path        string
		arrival     string
		returnTo    world.Location
		returnSpawn string
	}{
		{"deep_forest", deepForestMapPath, "from_forest", world.LocationForest, "forest_from_deep_forest"},
		{"ark_site", arkMapPath, "from_hub", world.LocationHub, "hub_from_ark_site"},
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
			if !tm.HasSpawnPoint(tc.arrival) {
				t.Errorf("stub map has no %s SpawnPoint", tc.arrival)
			}
			exits := tm.GetExits()
			if len(exits) != 1 || exits[0].TargetLocation != string(tc.returnTo) ||
				exits[0].TargetSpawn != tc.returnSpawn || exits[0].LockedPrompt != "" {
				t.Errorf("exits = %+v; want one unlocked exit to %s at %s", exits, tc.returnTo, tc.returnSpawn)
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

func TestEachWildAnimalLivesOnItsAgreedMap(t *testing.T) {
	call := func(kind, use, interact string) map[string]string {
		return map[string]string{
			"animal_type": kind, "behaviour": "skittish", "use": use, "taming_rule": "call",
			"call_steps": "call_1,call_2,call_3", "awareness_radius": "320",
			"interact_radius": interact, "spook_radius": "80",
		}
	}
	type want struct {
		x, y  int
		props map[string]string
	}
	tests := []struct {
		path    string
		loc     world.Location
		animals map[string]want
	}{
		{hubMapPath, world.LocationForest, map[string]want{
			"dog_0": {12288, 704, map[string]string{
				"animal_type": "DOG", "behaviour": "docile", "use": "companion",
				"taming_rule": "automatic", "wander_radius": "96",
			}},
			"cow_0":   {7920, 1560, call("COW", "mount", "200")},
			"horse_0": {10888, 800, call("HORSE", "mount", "200")},
			"goat_0":  {11392, 1216, call("GOAT", "companion", "160")},
		}},
		{deepForestMapPath, world.LocationDeepForest, map[string]want{
			"wolf_0": {6000, 1250, map[string]string{
				"animal_type": "WOLF", "behaviour": "hostile", "use": "none",
				"taming_rule": "offer_food", "food_steps": "3", "vision_radius": "160",
				"calm_hold_frames": "180", "interact_radius": "96",
			}},
		}},
		{arkMapPath, world.LocationArkSite, nil},
	}
	mapOf := map[string]string{}
	for _, tt := range tests {
		tm := loadWorldMap(t, tt.path)
		markers := tm.GetAnimals()
		if len(markers) != len(tt.animals) {
			t.Errorf("%s animals = %+v; want %d", tt.path, markers, len(tt.animals))
		}
		for _, m := range markers {
			if other, dup := mapOf[m.ID]; dup {
				t.Errorf("animal %q is on both %s and %s", m.ID, other, tt.path)
			}
			mapOf[m.ID] = tt.path
			w, ok := tt.animals[m.ID]
			if !ok || m.X != w.x || m.Y != w.y {
				t.Errorf("%s %s = (%d,%d); want (%d,%d)", tt.path, m.ID, m.X, m.Y, w.x, w.y)
				continue
			}
			for key, value := range w.props {
				if got := m.Properties[key]; got != value {
					t.Errorf("%s property %s = %q; want %q", m.ID, key, got, value)
				}
			}
			if w.props["taming_rule"] == "call" &&
				(m.Properties["reset_x"] != strconv.Itoa(w.x) || m.Properties["reset_y"] != strconv.Itoa(w.y)) {
				t.Errorf("%s reset point = (%s,%s); want its marker", m.ID, m.Properties["reset_x"], m.Properties["reset_y"])
			}
			if !onFloor(tm, image.Pt(m.X, m.Y)) {
				t.Errorf("%s is not on a Floor tile", m.ID)
			}
			if got := world.LocationAt(tm, m.X, m.Y, world.LocationDeepForest); tt.path == hubMapPath && got != tt.loc {
				t.Errorf("%s area = %q; want %q", m.ID, got, tt.loc)
			}
		}
	}

	hub := loadWorldMap(t, hubMapPath)
	if npcs := hub.GetNpcsPositionID(); len(npcs) != 0 {
		t.Errorf("hub NPCs = %+v; want none (decorative COW removed)", npcs)
	}
}

// TestDeepForestEntranceIsClear walks a straight line from the goat's clearing
// to the entrance. Only the brambles may stand in the way, between the return
// spot and the exit, so a return never leaves Noah behind them.
func TestDeepForestEntranceIsClear(t *testing.T) {
	hub := loadWorldMap(t, hubMapPath)
	exits := hub.GetExits()
	if len(exits) != 1 {
		t.Fatalf("hub exits = %d; want 1", len(exits))
	}
	exit := exits[0]
	sx, sy, ok := hub.GetSpawnPointPosition("forest_from_deep_forest")
	if !ok {
		t.Fatal("hub has no forest_from_deep_forest spawn")
	}
	if got := world.LocationAt(hub, sx, sy, ""); got != world.LocationForest {
		t.Errorf("return spot area = %q; want forest", got)
	}
	if gap := exit.X - exit.Width/2 - sx; gap <= 0 || gap > 2*hub.Tilewidth {
		t.Errorf("return spot is %d px before the entrance; want it beside it", gap)
	}
	const goatX = 11392
	halfLane := exit.Height / 2
	if exit.X <= goatX {
		t.Errorf("entrance x = %d; want it east of the goat", exit.X)
	}
	lane := image.Rect(goatX, exit.Y-halfLane, exit.X, exit.Y+halfLane)
	for x := lane.Min.X; x <= lane.Max.X; x += 32 {
		for _, y := range []int{lane.Min.Y, lane.Max.Y - 1} {
			if !onFloor(hub, image.Pt(x, y)) {
				t.Fatalf("lane point (%d,%d) is not on a Floor tile", x, y)
			}
		}
	}
	for _, item := range hub.GetItemsPositionID() {
		if item.BodyID == "barrier_deep_forest" {
			brambles := image.Rect(item.X, item.Y, item.X+hub.Tilewidth, item.Y+hub.Tileheight)
			if brambles.Min.X <= sx || brambles.Max.X > exit.X-exit.Width/2 ||
				brambles.Min.Y != lane.Min.Y || brambles.Max.Y != lane.Max.Y {
				t.Errorf("brambles %v do not fill the lane %v between the return spot and the exit", brambles, lane)
			}
			continue
		}
		r := image.Rect(item.X, item.Y, item.X+max(item.Width, 1), item.Y+max(item.Height, 1))
		if r.Overlaps(lane) {
			t.Errorf("%s at %v blocks the lane %v", item.ItemType, r, lane)
		}
	}
}

func TestAllMapExitsResolveOnTargetMaps(t *testing.T) {
	byID := phasesByID(t)
	maps := map[int]*tilemap.Tilemap{}
	for _, id := range []int{world.PhaseHub, world.PhaseDeepForest, world.PhaseArkSite} {
		phase, ok := byID[id]
		if !ok {
			t.Fatalf("phase %d missing", id)
		}
		maps[id] = loadWorldMap(t, phase.TilemapPath)
	}

	for _, phaseID := range []int{world.PhaseHub, world.PhaseDeepForest, world.PhaseArkSite} {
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
		for _, want := range []string{"hub_from_forest", "hub_from_ark_site", "farm_dog", "farm_cow", "forest_from_hub", "ark_from_hub", "forest_from_deep_forest"} {
			if _, ok := spawnBy[want]; !ok {
				t.Errorf("hub missing required spawn %q", want)
			}
		}

		landmarks := hub.GetLandmarks()
		landmarkIDs := make([]string, 0, len(landmarks))
		houseFound, arkFound := false, false
		for _, lm := range landmarks {
			landmarkIDs = append(landmarkIDs, lm.ID)
			anchors = append(anchors, anchor{"landmark " + lm.ID, lm.X, lm.Y})
			if lm.ID == "house" && lm.Type == "house" {
				houseFound = true
			}
			if lm.ID == "ark" && lm.Type == "ark" {
				arkFound = true
			}
		}
		checkUnique(t, "hub", "landmark", landmarkIDs)
		if !houseFound || !arkFound {
			t.Errorf("hub landmarks = %+v; want house and ark landmarks", landmarks)
		}

		counts := map[string]int{}
		for _, item := range hub.GetItemsPositionID() {
			counts[item.ItemType]++
		}
		if counts["TREE"] != 44 || counts["ROCK"] != 11 || counts["TREE_AREA"] != 11 {
			t.Errorf("hub harvestable items = %v; want 44 TREE + 11 ROCK + 8 TREE_AREA", counts)
		}
		for _, ex := range hub.GetExits() {
			anchors = append(anchors, anchor{"exit " + ex.ID, ex.X, ex.Y})
		}
		for _, marker := range hub.GetAnimals() {
			anchors = append(anchors, anchor{"animal " + marker.ID, marker.X, marker.Y})
		}
		checkAnchors(t, "hub", hub, anchors)
	}

	deepForest := loadWorldMap(t, deepForestMapPath)
	{
		var anchors []anchor
		if x, y, ok := deepForest.GetPlayerStartPosition(); !ok {
			t.Error("deep forest has no PlayerStart")
		} else {
			anchors = append(anchors, anchor{"PlayerStart", x, y})
		}
		spawns := deepForest.GetSpawnPoints()
		spawnNames := make([]string, 0, len(spawns))
		spawnBy := map[string]tilemap.SpawnPoint{}
		for _, sp := range spawns {
			spawnNames = append(spawnNames, sp.Name)
			spawnBy[sp.Name] = sp
			anchors = append(anchors, anchor{"spawn " + sp.Name, sp.X, sp.Y})
		}
		checkUnique(t, "deep forest", "spawn", spawnNames)
		if got := deepForest.GetNpcSpawnPoints(); len(got) != 0 {
			t.Errorf("deep forest NpcSpawns markers = %d; want none", len(got))
		}
		if _, ok := spawnBy["from_forest"]; !ok {
			t.Error("deep forest missing required spawn from_forest")
		}
		for _, ex := range deepForest.GetExits() {
			anchors = append(anchors, anchor{"exit " + ex.ID, ex.X, ex.Y})
		}
		for _, marker := range deepForest.GetAnimals() {
			anchors = append(anchors, anchor{"animal " + marker.ID, marker.X, marker.Y})
		}
		checkAnchors(t, "deep forest", deepForest, anchors)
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
