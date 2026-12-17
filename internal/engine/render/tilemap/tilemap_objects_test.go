package tilemap

import "testing"

func TestGetExitsParsesWorldSpaceAndProperties(t *testing.T) {
	tm := &Tilemap{
		Orientation: "isometric",
		Tilewidth:   256,
		Tileheight:  128,
		Layers: []*Layer{
			{
				Name:    ExitsLayerName,
				Type:    "objectgroup",
				Visible: false,
				Objects: []*Obstacle{
					{
						Id: 1, Name: "ToForest", X: 100, Y: 200, Width: 50, Height: 40,
						Properties: []Property{
							{Name: "exit_id", Value: "forest_exit"},
							{Name: "target_location", Value: "forest"},
							{Name: "target_spawn", Value: "from_hub"},
							{Name: "prompt_label", Value: "Travel to Forest"},
						},
					},
					{
						Id: 2, Name: "AliasExit", X: 10, Y: 20,
						Properties: []Property{
							{Name: "target", Value: "hub"},
							{Name: "spawn", Value: "from_forest"},
							{Name: "prompt", Value: "Return"},
						},
					},
					{Id: 3, Name: "ToForest", X: 1, Y: 2},
				},
			},
		},
	}
	exits := tm.GetExits()
	if len(exits) != 3 {
		t.Fatalf("exits = %d; want 3", len(exits))
	}
	first := exits[0]
	if first.ID != "forest_exit" || first.Name != "ToForest" {
		t.Errorf("first ID/name = %q/%q", first.ID, first.Name)
	}
	if first.X != 200 || first.Y != 200 || first.Width != 100 || first.Height != 40 {
		t.Errorf("first world rect = %d,%d %dx%d; want 200,200 100x40", first.X, first.Y, first.Width, first.Height)
	}
	if first.TargetLocation != "forest" || first.TargetSpawn != "from_hub" || first.PromptLabel != "Travel to Forest" {
		t.Errorf("first exit = %+v", first)
	}
	second := exits[1]
	if second.ID != "AliasExit" || second.X != 20 || second.Y != 20 {
		t.Errorf("second = %+v", second)
	}
	if second.TargetLocation != "hub" || second.TargetSpawn != "from_forest" || second.PromptLabel != "Return" {
		t.Errorf("second aliases not parsed: %+v", second)
	}
	// Duplicate IDs are made unique so space.AddBody never collides.
	if exits[2].ID == first.ID || exits[2].ID == "" {
		t.Errorf("duplicate exit ID = %q; want unique", exits[2].ID)
	}
}

func TestGetExitsNilAndMissingLayer(t *testing.T) {
	var tm *Tilemap
	if tm.GetExits() != nil {
		t.Error("nil tilemap GetExits must be nil")
	}
	if (&Tilemap{}).GetExits() != nil {
		t.Error("empty tilemap GetExits must be nil")
	}
	// Nil layer/object entries are skipped safely.
	withNil := &Tilemap{Layers: []*Layer{
		nil,
		{Name: ExitsLayerName, Objects: []*Obstacle{nil, {Name: "Only", X: 1, Y: 2}}},
	}}
	exits := withNil.GetExits()
	if len(exits) != 1 || exits[0].ID != "Only" || exits[0].TargetLocation != "" {
		t.Fatalf("exits = %+v", exits)
	}
}

func TestGetSpawnPointsAndLookup(t *testing.T) {
	tm := &Tilemap{
		Orientation: "isometric",
		Tilewidth:   256,
		Tileheight:  128,
		Layers: []*Layer{
			{
				Name:    SpawnPointsLayerName,
				Visible: false,
				Objects: []*Obstacle{
					{Id: 1, Name: "from_forest", X: 100, Y: 50},
					{Id: 2, Name: "named", X: 20, Y: 30, Properties: []Property{{Name: "spawn_id", Value: "from_ark"}}},
					{Id: 3, X: 5, Y: 6},
				},
			},
		},
	}
	spawns := tm.GetSpawnPoints()
	if len(spawns) != 3 {
		t.Fatalf("spawns = %d; want 3", len(spawns))
	}
	if spawns[0].ID != "from_forest" || spawns[0].X != 200 || spawns[0].Y != 50 {
		t.Errorf("first spawn = %+v; want world (200,50)", spawns[0])
	}
	if spawns[1].ID != "from_ark" || spawns[1].Name != "named" {
		t.Errorf("second spawn = %+v", spawns[1])
	}
	if spawns[2].ID == "" {
		t.Error("unnamed spawn should get fallback ID")
	}

	sp, ok := tm.FindSpawnPoint("from_forest")
	if !ok || sp == nil || sp.X != 200 || sp.Y != 50 {
		t.Fatalf("FindSpawnPoint = %+v,%v", sp, ok)
	}
	if x, y, ok := tm.GetSpawnPoint("from_forest"); !ok || x != 200 || y != 50 {
		t.Errorf("GetSpawnPoint = %d,%d,%v", x, y, ok)
	}
	if _, ok := tm.FindSpawnPoint("missing"); ok {
		t.Error("FindSpawnPoint(missing) found")
	}
	if _, ok := tm.FindSpawnPoint(""); ok {
		t.Error("FindSpawnPoint(empty) found")
	}
	if !tm.HasSpawnPoint("from_ark") || tm.HasSpawnPoint("missing") {
		t.Error("HasSpawnPoint results incorrect")
	}

	var nilTM *Tilemap
	if nilTM.GetSpawnPoints() != nil || nilTM.HasSpawnPoint("x") {
		t.Error("nil tilemap spawn lookups must be empty")
	}
	if _, _, ok := nilTM.GetSpawnPoint("x"); ok {
		t.Error("nil tilemap GetSpawnPoint must be false")
	}
	if sp, ok := nilTM.FindSpawnPoint("x"); ok || sp != nil {
		t.Error("nil tilemap FindSpawnPoint must be false")
	}
}

func TestGetLandmarksParsesLayers(t *testing.T) {
	tm := &Tilemap{
		Orientation: "isometric",
		Tilewidth:   256,
		Tileheight:  128,
		Layers: []*Layer{
			nil,
			{Name: LandmarksLayerName, Objects: []*Obstacle{nil}},
			{
				Name: LandmarksLayerName,
				Objects: []*Obstacle{
					{
						Id: 116, Name: "House", Type: "house", X: 200, Y: 100, Width: 40, Height: 80,
						Properties: []Property{
							{Name: "landmark_id", Value: "house_0"},
							{Name: "landmark_type", Value: "house"},
						},
					},
					{Id: 117, Name: "TypeOnly", Type: "well", X: 10, Y: 20},
					{Id: 118, X: 1, Y: 2},
					{Id: 119, Name: "House", X: 3, Y: 4},
				},
			},
		},
	}
	landmarks := tm.GetLandmarks()
	if len(landmarks) != 4 {
		t.Fatalf("landmarks = %d; want 4", len(landmarks))
	}
	first := landmarks[0]
	if first.ID != "house_0" || first.Name != "House" || first.Type != "house" {
		t.Errorf("first landmark = %+v", first)
	}
	if first.X != 400 || first.Y != 100 || first.Width != 80 || first.Height != 80 {
		t.Errorf("first world rect = %d,%d %dx%d; want 400,100 80x80", first.X, first.Y, first.Width, first.Height)
	}
	if landmarks[1].ID != "TypeOnly" || landmarks[1].Type != "well" {
		t.Errorf("second landmark = %+v", landmarks[1])
	}
	if landmarks[2].ID == "" {
		t.Error("fallback landmark ID must be non-empty")
	}
	if landmarks[3].ID == first.ID {
		t.Error("duplicate landmark IDs must be disambiguated")
	}
	var nilTM *Tilemap
	if nilTM.GetLandmarks() != nil {
		t.Error("nil tilemap GetLandmarks must be nil")
	}
	if (&Tilemap{}).GetLandmarks() != nil {
		t.Error("empty tilemap GetLandmarks must be nil")
	}
}

func TestGetPlayerStartPositionEmptyLayerIsRejected(t *testing.T) {
	tm := &Tilemap{
		Layers:   []*Layer{{Name: "PlayerStart", Type: "objectgroup", Visible: true}},
		Tilesets: []*Tileset{{}},
	}
	if x, y, ok := tm.GetPlayerStartPosition(); ok || x != 0 || y != 0 {
		t.Errorf("empty PlayerStart = %d,%d,%v; want 0,0,false", x, y, ok)
	}
	// HasPlayerStartPosition still checks layer presence for legacy callers.
	if tm.HasPlayerStartPosition() {
		t.Error("empty PlayerStart layer must not report a position")
	}
}
