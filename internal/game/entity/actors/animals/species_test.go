package animals

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
)

func speciesRepoRoot(t *testing.T) string {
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

func validSpeciesEntry() map[string]any {
	return map[string]any{
		"id":               "cow",
		"name":             "cow",
		"entity":           "assets/entities/npcs/cow.json",
		"use":              "mount",
		"role":             "none",
		"taming_rule":      "call_shout_mood",
		"variant":          "cow",
		"behaviour":        "skittish",
		"mount_speed":      0.9,
		"food_steps":       0,
		"vision_radius":    0,
		"calm_hold_frames": 0,
		"rule": map[string]any{
			"interact_radius":  200,
			"awareness_radius": 320,
			"spook_radius":     80,
			"call_steps":       3,
			"failure_reaction": "knockback",
			"call_move":        "retreat_return",
		},
	}
}

func speciesJSON(t *testing.T, entries ...map[string]any) []byte {
	t.Helper()
	if len(entries) == 0 {
		entries = []map[string]any{validSpeciesEntry()}
	}
	raw, err := json.Marshal(map[string]any{"species": entries})
	if err != nil {
		t.Fatalf("marshal species: %v", err)
	}
	return raw
}

func loadRawSpecies(t *testing.T, raw []byte) (SpeciesData, error) {
	t.Helper()
	fsys := fstest.MapFS{
		SpeciesDataPath: &fstest.MapFile{Data: raw},
	}
	return LoadSpeciesData(fsys, SpeciesDataPath)
}

func TestLoadSpeciesDataAssets(t *testing.T) {
	data, err := LoadSpeciesData(os.DirFS(speciesRepoRoot(t)), SpeciesDataPath)
	if err != nil {
		t.Fatalf("LoadSpeciesData: %v", err)
	}
	if len(data.Species) != 5 {
		t.Fatalf("species = %d; want 5", len(data.Species))
	}

	tests := []struct {
		id             SpeciesID
		name           string
		entity         string
		use            UseKind
		role           Role
		tamingRule     TamingRuleKind
		variant        string
		behaviour      Behaviour
		mountSpeed     float64
		foodSteps      int
		visionRadius   int
		calmHoldFrames int
		interact       int
		awareness      int
		spook          int
		callSteps      int
		failure        FailureReaction
		callMove       CallMove
	}{
		{SpeciesDog, "dog", "assets/entities/npcs/dog.json", UseCompanion, RoleNone, TamingRuleAutomatic, "", BehaviourDocile, 0, 0, 0, 0, 96, 0, 0, 0, "", ""},
		{SpeciesCow, "cow", "assets/entities/npcs/cow.json", UseMount, RoleNone, TamingRuleCallShoutMood, "cow", BehaviourSkittish, 0.9, 0, 0, 0, 200, 320, 80, 3, FailureKnockback, CallMoveRetreatReturn},
		{SpeciesHorse, "horse", "assets/entities/npcs/horse.json", UseMount, RoleNone, TamingRuleCallShoutMood, "horse", BehaviourSkittish, 2.0, 0, 0, 0, 200, 320, 80, 3, FailureKnockback, CallMoveAvoid},
		{SpeciesGoat, "goat", "assets/entities/npcs/goat.json", UseCompanion, RoleBarrierBreaker, TamingRuleCallShoutMood, "goat", BehaviourSkittish, 0, 0, 0, 0, 160, 320, 80, 3, FailureChargeKnockback, CallMoveRetreatReturn},
		{SpeciesWolf, "wolf", "assets/entities/npcs/wolf.json", UseNone, RoleNone, TamingRuleOfferFood, "", BehaviourHostile, 0, 3, 160, 180, 96, 0, 0, 0, FailureKnockback, CallMoveNone},
	}
	for _, tt := range tests {
		t.Run(string(tt.id), func(t *testing.T) {
			s, ok := data.ByID(tt.id)
			if !ok {
				t.Fatalf("species %q missing", tt.id)
			}
			if s.Name != tt.name || s.Entity != tt.entity {
				t.Errorf("name/entity = %q/%q; want %q/%q", s.Name, s.Entity, tt.name, tt.entity)
			}
			if s.Use != tt.use || s.Role != tt.role || s.TamingRule != tt.tamingRule {
				t.Errorf("use/role/rule = %q/%q/%q; want %q/%q/%q",
					s.Use, s.Role, s.TamingRule, tt.use, tt.role, tt.tamingRule)
			}
			if s.Variant != tt.variant || s.Behaviour != tt.behaviour {
				t.Errorf("variant/behaviour = %q/%q; want %q/%q", s.Variant, s.Behaviour, tt.variant, tt.behaviour)
			}
			if s.MountSpeed != tt.mountSpeed {
				t.Errorf("mount_speed = %v; want %v", s.MountSpeed, tt.mountSpeed)
			}
			if s.FoodSteps != tt.foodSteps || s.VisionRadius != tt.visionRadius || s.CalmHoldFrames != tt.calmHoldFrames {
				t.Errorf("wolf values = %d/%d/%d; want %d/%d/%d",
					s.FoodSteps, s.VisionRadius, s.CalmHoldFrames,
					tt.foodSteps, tt.visionRadius, tt.calmHoldFrames)
			}
			r := s.Rule
			if r.InteractRadius != tt.interact || r.AwarenessRadius != tt.awareness || r.SpookRadius != tt.spook {
				t.Errorf("radii = %d/%d/%d; want %d/%d/%d",
					r.InteractRadius, r.AwarenessRadius, r.SpookRadius,
					tt.interact, tt.awareness, tt.spook)
			}
			if r.CallSteps != tt.callSteps || r.FailureReaction != tt.failure || r.CallMove != tt.callMove {
				t.Errorf("rule = steps %d failure %q call_move %q; want %d/%q/%q",
					r.CallSteps, r.FailureReaction, r.CallMove, tt.callSteps, tt.failure, tt.callMove)
			}
		})
	}

	// Only the goat has the barrier_breaker role.
	breakers := 0
	for _, s := range data.Species {
		if s.HasRole(RoleBarrierBreaker) {
			breakers++
			if s.ID != SpeciesGoat {
				t.Errorf("species %q has barrier_breaker; only goat may", s.ID)
			}
		}
	}
	if breakers != 1 {
		t.Errorf("barrier_breaker species = %d; want 1", breakers)
	}
	if horse, _ := data.ByID(SpeciesHorse); !(horse.MountSpeed > 1.45) {
		t.Errorf("horse mount_speed = %v; want faster than Noah on foot", horse.MountSpeed)
	}
}

func TestLoadSpeciesDataRejectsMalformed(t *testing.T) {
	mutate := func(fn func(entry map[string]any)) []byte {
		entry := validSpeciesEntry()
		fn(entry)
		return speciesJSON(t, entry)
	}
	rule := func(entry map[string]any) map[string]any {
		return entry["rule"].(map[string]any)
	}
	tests := []struct {
		name    string
		raw     []byte
		wantErr string
	}{
		{"bad json", []byte("{"), "species data"},
		{"empty list", []byte(`{"species":[]}`), "species must not be empty"},
		{"missing id", mutate(func(e map[string]any) { delete(e, "id") }), "missing id"},
		{"unknown id", mutate(func(e map[string]any) { e["id"] = "dragon" }), "unknown id"},
		{"missing name", mutate(func(e map[string]any) { delete(e, "name") }), "missing name"},
		{"missing entity", mutate(func(e map[string]any) { delete(e, "entity") }), "missing entity"},
		{"missing use", mutate(func(e map[string]any) { delete(e, "use") }), "missing use"},
		{"invalid use", mutate(func(e map[string]any) { e["use"] = "pet" }), "invalid use"},
		{"invalid role", mutate(func(e map[string]any) { e["role"] = "speed_boost" }), "invalid role"},
		{"missing taming_rule", mutate(func(e map[string]any) { delete(e, "taming_rule") }), "missing taming_rule"},
		{"invalid taming_rule", mutate(func(e map[string]any) { e["taming_rule"] = "magic" }), "invalid taming_rule"},
		{"missing behaviour", mutate(func(e map[string]any) { delete(e, "behaviour") }), "missing behaviour"},
		{"invalid behaviour", mutate(func(e map[string]any) { e["behaviour"] = "angry" }), "invalid behaviour"},
		{"missing variant", mutate(func(e map[string]any) { e["variant"] = "" }), "missing variant"},
		{"mount speed zero", mutate(func(e map[string]any) { e["mount_speed"] = 0 }), "mount_speed must be positive"},
		{"non-mount speed set", mutate(func(e map[string]any) {
			e["use"] = "companion"
			e["mount_speed"] = 2.0
		}), "mount_speed must be 0"},
		{"barrier role on mount", mutate(func(e map[string]any) { e["role"] = "barrier_breaker" }), "requires companion use"},
		{"invalid failure", mutate(func(e map[string]any) { rule(e)["failure_reaction"] = "explode" }), "invalid failure_reaction"},
		{"invalid call move", mutate(func(e map[string]any) { rule(e)["call_move"] = "teleport" }), "invalid call_move"},
		{"zero call steps", mutate(func(e map[string]any) { rule(e)["call_steps"] = 0 }), "call_steps must be positive"},
		{"zero radii", mutate(func(e map[string]any) { rule(e)["spook_radius"] = 0 }), "rule radii must be positive"},
		{"spook above interact", mutate(func(e map[string]any) { rule(e)["spook_radius"] = 250 }), "rule radii must satisfy"},
		{"interact above awareness", mutate(func(e map[string]any) { rule(e)["interact_radius"] = 400 }), "rule radii must satisfy"},
		{"negative mount speed", mutate(func(e map[string]any) { e["mount_speed"] = -1 }), "invalid mount_speed"},
		{"wolf missing wolf values", speciesJSON(t, map[string]any{
			"id": "wolf", "name": "wolf", "entity": "assets/entities/npcs/wolf.json",
			"use": "none", "role": "none", "taming_rule": "offer_food", "variant": "",
			"behaviour": "hostile", "mount_speed": 0,
			"rule": map[string]any{"interact_radius": 96, "failure_reaction": "knockback", "call_move": "none"},
		}), "food_steps must be positive"},
		{"wolf with mount use", speciesJSON(t, map[string]any{
			"id": "wolf", "name": "wolf", "entity": "assets/entities/npcs/wolf.json",
			"use": "mount", "role": "none", "taming_rule": "offer_food", "variant": "",
			"behaviour": "hostile", "mount_speed": 1.0,
			"food_steps": 3, "vision_radius": 160, "calm_hold_frames": 180,
			"rule": map[string]any{"interact_radius": 96, "failure_reaction": "knockback", "call_move": "none"},
		}), "offer_food requires none use"},
		{"duplicate id", speciesJSON(t, validSpeciesEntry(), validSpeciesEntry()), "duplicate id"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := loadRawSpecies(t, tt.raw)
			if err == nil {
				t.Fatalf("LoadSpeciesData(%s) error = nil; want error", tt.name)
			}
			if !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("error = %q; want substring %q", err.Error(), tt.wantErr)
			}
		})
	}

	if _, err := LoadSpeciesData(fstest.MapFS{}, SpeciesDataPath); err == nil {
		t.Error("LoadSpeciesData(missing file) error = nil; want error")
	}
}

func TestSpeciesDataRoleNormalizesEmpty(t *testing.T) {
	entry := validSpeciesEntry()
	entry["role"] = ""
	data, err := loadRawSpecies(t, speciesJSON(t, entry))
	if err != nil {
		t.Fatalf("LoadSpeciesData: %v", err)
	}
	s, ok := data.ByID(SpeciesCow)
	if !ok {
		t.Fatal("cow missing")
	}
	if s.Role != RoleNone || !s.HasRole(RoleNone) || s.HasRole(RoleBarrierBreaker) {
		t.Errorf("role = %q; want normalized none", s.Role)
	}
	empty := Species{}
	if !empty.HasRole(RoleNone) || empty.HasRole(RoleBarrierBreaker) {
		t.Error("zero Species HasRole did not treat empty role as none")
	}
	var missing SpeciesData
	if _, ok := missing.ByID(SpeciesDog); ok {
		t.Error("empty SpeciesData found dog")
	}
}

func TestSpeciesEnumsValid(t *testing.T) {
	for _, id := range []SpeciesID{SpeciesDog, SpeciesCow, SpeciesHorse, SpeciesGoat, SpeciesWolf} {
		if !id.Valid() {
			t.Errorf("SpeciesID(%q).Valid() = false; want true", id)
		}
	}
	if SpeciesID("dragon").Valid() {
		t.Error("SpeciesID(dragon).Valid() = true; want false")
	}
	for _, role := range []Role{RoleNone, RoleBarrierBreaker} {
		if !role.Valid() {
			t.Errorf("Role(%q).Valid() = false; want true", role)
		}
	}
	if Role("speed_boost").Valid() {
		t.Error("Role(speed_boost).Valid() = true; want false")
	}
	for _, kind := range []TamingRuleKind{TamingRuleAutomatic, TamingRuleCallShoutMood, TamingRuleOfferFood} {
		if !kind.Valid() {
			t.Errorf("TamingRuleKind(%q).Valid() = false; want true", kind)
		}
	}
	if TamingRuleKind("magic").Valid() {
		t.Error("TamingRuleKind(magic).Valid() = true; want false")
	}
	for _, reaction := range []FailureReaction{FailureKnockback, FailureChargeKnockback} {
		if !reaction.Valid() {
			t.Errorf("FailureReaction(%q).Valid() = false; want true", reaction)
		}
	}
	if FailureReaction("explode").Valid() {
		t.Error("FailureReaction(explode).Valid() = true; want false")
	}
	for _, move := range []CallMove{CallMoveRetreatReturn, CallMoveAvoid, CallMoveNone} {
		if !move.Valid() {
			t.Errorf("CallMove(%q).Valid() = false; want true", move)
		}
	}
	if CallMove("teleport").Valid() {
		t.Error("CallMove(teleport).Valid() = true; want false")
	}
}
