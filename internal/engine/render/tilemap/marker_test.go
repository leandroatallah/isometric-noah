package tilemap

import "testing"

func TestGetAnimalsAndPuzzlesMarkers(t *testing.T) {
	tm := &Tilemap{
		Orientation: "isometric",
		Tilewidth:   256,
		Tileheight:  128,
		Layers: []*Layer{
			{
				Name: "Animals", Type: "objectgroup", Visible: false,
				Objects: []*Obstacle{
					{
						Id: 7, Name: "DogObject", X: 100, Y: 200, Width: 20, Height: 40,
						Properties: []Property{
							stringProp("body_id", "dog_1"),
							stringProp("behaviour", "mystery"),
							stringProp("rule", "unknown_rule"),
							stringProp("custom_note", "kept"),
						},
					},
					{
						Id: 8, Name: "", X: 50, Y: 60, Width: -10, Height: -20,
					},
					{Id: 9, Name: "IgnoreNil"},
					nil,
				},
			},
			{
				Name: "Puzzles", Type: "objectgroup", Visible: false,
				Objects: []*Obstacle{
					{
						Id: 10, Name: "GatePuzzle", X: 300, Y: 400,
						Properties: []Property{stringProp("step", "gate_closed")},
					},
				},
			},
		},
	}

	animals := tm.GetAnimals()
	if len(animals) != 3 {
		t.Fatalf("GetAnimals len = %d; want 3 (nil object skipped)", len(animals))
	}
	dog := animals[0]
	if dog.ID != "dog_1" || dog.X != 220 || dog.Y != 220 || dog.Width != 40 || dog.Height != 40 {
		t.Errorf("dog marker = %+v; want id dog_1 center (220,220) 40x40", dog)
	}
	if dog.Properties["behaviour"] != "mystery" || dog.Properties["rule"] != "unknown_rule" ||
		dog.Properties["custom_note"] != "kept" {
		t.Errorf("dog properties = %v; want all strings preserved", dog.Properties)
	}
	fallback := animals[1]
	if fallback.ID != "animals_8" {
		t.Errorf("fallback ID = %q; want animals_8", fallback.ID)
	}
	if fallback.X != 100 || fallback.Y != 60 || fallback.Width != 0 || fallback.Height != 0 {
		t.Errorf("negative rect marker = %+v; want point (100,60) 0x0", fallback)
	}
	named := animals[2]
	if named.ID != "IgnoreNil" {
		t.Errorf("name fallback ID = %q; want IgnoreNil", named.ID)
	}

	puzzles := tm.GetPuzzles()
	if len(puzzles) != 1 {
		t.Fatalf("GetPuzzles len = %d; want 1", len(puzzles))
	}
	if puzzles[0].ID != "GatePuzzle" || puzzles[0].X != 600 || puzzles[0].Y != 400 ||
		puzzles[0].Properties["step"] != "gate_closed" {
		t.Errorf("puzzle marker = %+v; want GatePuzzle at (600,400) with step", puzzles[0])
	}

	tm.Layers = append(tm.Layers, &Layer{Name: "Default", Type: "tilelayer"})
	if got := tm.GetAnimals(); len(got) != 3 {
		t.Errorf("layer type ignored? GetAnimals = %d; want 3", len(got))
	}

	var nilMap *Tilemap
	if got := nilMap.GetAnimals(); len(got) != 0 {
		t.Errorf("nil GetAnimals = %d; want 0", len(got))
	}
	if got := nilMap.GetPuzzles(); len(got) != 0 {
		t.Errorf("nil GetPuzzles = %d; want 0", len(got))
	}
	empty := &Tilemap{}
	if got := empty.GetAnimals(); len(got) != 0 {
		t.Errorf("missing Animals layer = %d; want 0", len(got))
	}
	if got := empty.GetPuzzles(); len(got) != 0 {
		t.Errorf("missing Puzzles layer = %d; want 0", len(got))
	}
}
