package tilemap

import "testing"

func stringProp(name, value string) Property {
	return Property{Name: name, Type: "string", Value: value}
}

func TestGetExitsSpawnPointsAndLandmarksFromHiddenLayers(t *testing.T) {
	tm := &Tilemap{
		Orientation: "isometric",
		Tilewidth:   256,
		Tileheight:  128,
		Tilesets:    []*Tileset{{Firstgid: 1}},
		Layers: []*Layer{
			{
				Name: "PlayerStart", Type: "objectgroup", Visible: true,
				Objects: []*Obstacle{{Id: 1, X: 4024, Y: 2112}},
			},
			{
				Name: "Exits", Type: "objectgroup", Visible: false,
				Objects: []*Obstacle{
					{
						Id: 20, Name: "ForestExit", X: 4100, Y: 2200,
						Properties: []Property{
							stringProp("body_id", "exit_forest"),
							stringProp("target_location", "forest"),
							stringProp("target_spawn", "from_hub"),
							stringProp("prompt", "Go to Forest"),
							stringProp("locked_prompt", "Finish the Ark"),
							stringProp("requires_ark_complete", " TRUE "),
						},
					},
					{
						Id: 21, Name: "NamedExit", X: 4200, Y: 2300,
						Properties: []Property{
							stringProp("target_location", "ark_site"),
							stringProp("target_spawn", "from_hub"),
							stringProp("prompt", "Go to Ark Site"),
						},
					},
					{Id: 22, X: 4300, Y: 2400},
				},
			},
			{
				Name: "SpawnPoints", Type: "objectgroup", Visible: false,
				Objects: []*Obstacle{
					{
						Id: 30, Name: "hub_from_forest", X: 4000, Y: 2000,
					},
					{
						Id: 31, Name: "ignored_name", X: 4050, Y: 2050,
						Properties: []Property{stringProp("spawn_id", "hub_from_ark_site")},
					},
				},
			},
			{
				Name: "Landmarks", Type: "objectgroup", Visible: false,
				Objects: []*Obstacle{{
					Id: 40, Name: "HouseObject", X: 3900, Y: 1600, Width: 32, Height: 64,
					Properties: []Property{
						stringProp("body_id", "house"),
						stringProp("landmark_type", "house"),
					},
				}},
			},
		},
	}

	exits := tm.GetExits()
	if len(exits) != 3 {
		t.Fatalf("GetExits len = %d; want 3", len(exits))
	}
	first := exits[0]
	if first.ID != "exit_forest" || first.TargetLocation != "forest" ||
		first.TargetSpawn != "from_hub" || first.Prompt != "Go to Forest" ||
		first.LockedPrompt != "Finish the Ark" || !first.RequiresArkComplete {
		t.Errorf("first exit = %+v; want parsed fields and gate", first)
	}
	if exits[1].RequiresArkComplete || exits[2].RequiresArkComplete {
		t.Error("exits without requires_ark_complete must stay open")
	}
	if first.X != 8200 || first.Y != 2200 {
		t.Errorf("first exit pos = (%d,%d); want (8200,2200) world", first.X, first.Y)
	}
	if exits[1].ID != "NamedExit" {
		t.Errorf("exit without body_id ID = %q; want fallback name NamedExit", exits[1].ID)
	}
	if exits[2].ID == "" {
		t.Error("exit without body_id/name must still receive a non-empty ID")
	}

	spawns := tm.GetSpawnPoints()
	if len(spawns) != 2 {
		t.Fatalf("GetSpawnPoints len = %d; want 2", len(spawns))
	}
	if spawns[0].Name != "hub_from_forest" || spawns[0].X != 8000 || spawns[0].Y != 2000 {
		t.Errorf("spawn[0] = %+v; want hub_from_forest at (8000,2000)", spawns[0])
	}
	if spawns[1].Name != "hub_from_ark_site" || spawns[1].X != 8100 || spawns[1].Y != 2050 {
		t.Errorf("spawn[1] = %+v; want spawn_id override hub_from_ark_site at (8100,2050)", spawns[1])
	}
	if !tm.HasSpawnPoint("hub_from_forest") {
		t.Error("HasSpawnPoint(hub_from_forest) = false; want true")
	}
	if tm.HasSpawnPoint("missing") {
		t.Error("HasSpawnPoint(missing) = true; want false")
	}

	if x, y, ok := tm.GetSpawnPointPosition("hub_from_forest"); !ok || x != 8000 || y != 2000 {
		t.Errorf("GetSpawnPointPosition = (%d,%d,%v); want (8000,2000,true)", x, y, ok)
	}
	if _, _, ok := tm.GetSpawnPointPosition("missing"); ok {
		t.Error("GetSpawnPointPosition(missing) ok = true; want false")
	}

	if x, y, ok := tm.ResolveSpawnPosition("hub_from_forest"); !ok || x != 8000 || y != 2000 {
		t.Errorf("ResolveSpawnPosition named = (%d,%d,%v); want marker", x, y, ok)
	}
	if x, y, ok := tm.ResolveSpawnPosition("missing"); !ok || x != 8048 || y != 2112 {
		t.Errorf("ResolveSpawnPosition fallback = (%d,%d,%v); want PlayerStart (8048,2112,true)", x, y, ok)
	}
	if x, y, ok := tm.ResolveSpawnPosition(""); !ok || x != 8048 || y != 2112 {
		t.Errorf("ResolveSpawnPosition empty = (%d,%d,%v); want PlayerStart", x, y, ok)
	}

	landmarks := tm.GetLandmarks()
	if len(landmarks) != 1 {
		t.Fatalf("GetLandmarks len = %d; want 1", len(landmarks))
	}
	lm := landmarks[0]
	if lm.ID != "house" || lm.Type != "house" {
		t.Errorf("landmark = %+v; want id/type house", lm)
	}
	if got := lm.Properties["body_id"]; got != "house" {
		t.Errorf("landmark property body_id = %q; want house", got)
	}
	if got := lm.Properties["landmark_type"]; got != "house" {
		t.Errorf("landmark property landmark_type = %q; want house", got)
	}
	// x scales by Tilewidth/Tileheight=2, width too; height/y stay 1:1.
	if lm.X != 7800 || lm.Y != 1600 || lm.Width != 64 || lm.Height != 64 {
		t.Errorf("landmark rect = (%d,%d,%d,%d); want (7800,1600,64,64)", lm.X, lm.Y, lm.Width, lm.Height)
	}
}

func TestGetNpcSpawnPointsParsesAllowedMarkers(t *testing.T) {
	tm := &Tilemap{
		Orientation: "isometric",
		Tilewidth:   256,
		Tileheight:  128,
		Layers: []*Layer{{
			Name: "NpcSpawns", Type: "objectgroup", Visible: true,
			Objects: []*Obstacle{
				{Id: 1, Name: "npc_0", X: 3760, Y: 1620},
				{Id: 2, Name: "npc_1", X: 3825, Y: 1750},
			},
		}},
	}
	got := tm.GetNpcSpawnPoints()
	if len(got) != 2 {
		t.Fatalf("GetNpcSpawnPoints len = %d; want 2", len(got))
	}
	if got[0].ID != "npc_0" || got[0].X != 7520 || got[0].Y != 1620 {
		t.Errorf("npc_0 = %+v; want id npc_0 at (7520,1620)", got[0])
	}
	if got[1].ID != "npc_1" || got[1].X != 7650 || got[1].Y != 1750 {
		t.Errorf("npc_1 = %+v; want id npc_1 at (7650,1750)", got[1])
	}
	var nilMap *Tilemap
	if got := nilMap.GetNpcSpawnPoints(); len(got) != 0 {
		t.Errorf("nil map NpcSpawns = %+v; want none", got)
	}
}

func TestGetCameraAreasParsesLayer(t *testing.T) {
	tm := &Tilemap{
		Orientation: "isometric",
		Tilewidth:   256,
		Tileheight:  128,
		Layers: []*Layer{{
			Name: "CameraAreas", Type: "objectgroup", Visible: false,
			Objects: []*Obstacle{
				{Id: 1, Name: "farm", X: 100, Y: 50, Width: 200, Height: 100},
				{Id: 2, Name: "point", X: 10, Y: 20},
			},
		}},
	}
	areas := tm.GetCameraAreas()
	if len(areas) != 1 {
		t.Fatalf("GetCameraAreas len = %d; want 1", len(areas))
	}
	if areas[0].ID != "farm" || areas[0].X != 200 || areas[0].Y != 50 ||
		areas[0].Width != 400 || areas[0].Height != 100 {
		t.Errorf("camera area = %+v; want farm world (200,50,400,100)", areas[0])
	}

	legacy := &Tilemap{
		Orientation: "isometric",
		Tilewidth:   256,
		Tileheight:  128,
		Layers: []*Layer{{
			Name: "Camera", Type: "objectgroup", Visible: true,
			Objects: []*Obstacle{{Id: 1, Name: "room", X: 10, Y: 20, Width: 30, Height: 40}},
		}},
	}
	if got := legacy.GetCameraAreas(); len(got) != 1 || got[0].ID != "room" {
		t.Errorf("legacy Camera layer areas = %+v; want one room", got)
	}
}

func TestGetExitsUsesRectCenterAndDimensions(t *testing.T) {
	tm := &Tilemap{
		Orientation: "isometric",
		Tilewidth:   256,
		Tileheight:  128,
		Layers: []*Layer{{
			Name: "Exits", Type: "objectgroup", Visible: false,
			Objects: []*Obstacle{
				{
					Id: 302, Name: "ForestExit",
					X: 3967, Y: 1408, Width: 128, Height: 128,
					Properties: []Property{stringProp("target_location", "forest")},
				},
				{Id: 303, Name: "PointExit", X: 4224, Y: 1920},
			},
		}},
	}

	exits := tm.GetExits()
	if len(exits) != 2 {
		t.Fatalf("GetExits len = %d; want 2", len(exits))
	}
	rectExit := exits[0]
	if rectExit.Width != 256 || rectExit.Height != 128 {
		t.Errorf("rect exit size = %dx%d; want 256x128 world", rectExit.Width, rectExit.Height)
	}
	if rectExit.X != 8062 || rectExit.Y != 1472 {
		t.Errorf("rect exit center = (%d,%d); want (8062,1472)", rectExit.X, rectExit.Y)
	}
	pointExit := exits[1]
	if pointExit.Width != 0 || pointExit.Height != 0 {
		t.Errorf("point exit size = %dx%d; want 0x0", pointExit.Width, pointExit.Height)
	}
	if pointExit.X != 8448 || pointExit.Y != 1920 {
		t.Errorf("point exit = (%d,%d); want (8448,1920)", pointExit.X, pointExit.Y)
	}
}

func TestResolveSpawnPositionFailsWhenNoMarkerOrPlayerStart(t *testing.T) {
	tm := &Tilemap{
		Orientation: "isometric",
		Tilewidth:   256,
		Tileheight:  128,
		Tilesets:    []*Tileset{{Firstgid: 1}},
		Layers: []*Layer{{
			Name: "SpawnPoints", Type: "objectgroup", Visible: false,
			Objects: []*Obstacle{{Id: 1, Name: "from_hub", X: 4000, Y: 2000}},
		}},
	}
	if _, _, ok := tm.ResolveSpawnPosition("missing"); ok {
		t.Fatal("ResolveSpawnPosition(missing) ok = true; want false without PlayerStart")
	}
	if _, _, ok := tm.ResolveSpawnPosition(""); ok {
		t.Fatal("ResolveSpawnPosition(empty) ok = true; want false without PlayerStart")
	}
	if x, y, ok := tm.ResolveSpawnPosition("from_hub"); !ok || x != 8000 || y != 2000 {
		t.Errorf("ResolveSpawnPosition(from_hub) = (%d,%d,%v); want marker", x, y, ok)
	}
	if got := tm.GetExits(); len(got) != 0 {
		t.Errorf("GetExits on map without Exits = %d; want 0", len(got))
	}
	if got := tm.GetSpawnPoints(); len(got) != 1 {
		t.Errorf("GetSpawnPoints = %d; want 1", len(got))
	}
	if got := tm.GetLandmarks(); len(got) != 0 {
		t.Errorf("GetLandmarks on map without Landmarks = %d; want 0", len(got))
	}

	var nilMap *Tilemap
	if nilMap.HasSpawnPoint("x") || len(nilMap.GetExits()) != 0 ||
		len(nilMap.GetSpawnPoints()) != 0 || len(nilMap.GetLandmarks()) != 0 {
		t.Error("nil tilemap accessors must be safe and empty")
	}
}
