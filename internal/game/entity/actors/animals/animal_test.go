package animals

import (
	"testing"

	"github.com/boilerplate/ebiten-template/internal/engine/contracts/body"
	"github.com/boilerplate/ebiten-template/internal/engine/input"
	bodyphysics "github.com/boilerplate/ebiten-template/internal/engine/physics/body"
	isometrickit "github.com/boilerplate/ebiten-template/internal/kit/isometric"
)

func newTestBody(x, y, w, h int) *bodyphysics.CollidableBody {
	b := bodyphysics.NewCollidableBodyFromRect(bodyphysics.NewRect(0, 0, w, h))
	b.SetPosition(x, y)
	return b
}

var _ body.Collidable = (*bodyphysics.CollidableBody)(nil)

type fakeStore struct {
	captured map[string]UseKind
	active   map[string]bool
	location map[string]string

	captureCalls  int
	activateCalls int
	wantLocation  string
}

func newFakeStore() *fakeStore {
	return &fakeStore{
		captured: make(map[string]UseKind),
		active:   make(map[string]bool),
		location: make(map[string]string),
	}
}

func (s *fakeStore) AnimalCaptured(id string) bool {
	_, ok := s.captured[id]
	return ok
}

func (s *fakeStore) AnimalActive(id string) bool {
	return s.active[id]
}

func (s *fakeStore) CaptureAnimal(id string, use UseKind, location string) bool {
	s.captureCalls++
	if id == "" || !use.Valid() || s.wantLocation != "" && location != s.wantLocation {
		return false
	}
	if _, exists := s.captured[id]; exists {
		return false
	}
	s.captured[id] = use
	s.location[id] = location
	return true
}

func (s *fakeStore) ActivateAnimal(id, location string) bool {
	s.activateCalls++
	use, ok := s.captured[id]
	if !ok || !use.Usable() || s.active[id] {
		return false
	}
	if s.wantLocation != "" && location != s.wantLocation {
		return false
	}
	if s.location[id] != location {
		return false
	}
	s.active[id] = true
	return true
}

var _ Store = (*fakeStore)(nil)

func TestParseAndLabels(t *testing.T) {
	tests := []struct {
		name      string
		input     string
		wantKind  string
		wantLabel string
		wantValid bool
	}{
		{name: "docile", input: " docile ", wantKind: "docile", wantLabel: "Docile", wantValid: true},
		{name: "skittish", input: "SKITTISH", wantKind: "skittish", wantLabel: "Skittish", wantValid: true},
		{name: "hostile", input: "hostile", wantKind: "hostile", wantLabel: "Hostile", wantValid: true},
		{name: "unknown defaults docile", input: "mystery", wantKind: "docile", wantLabel: "Docile", wantValid: true},
		{name: "empty defaults docile", input: "", wantKind: "docile", wantLabel: "Docile", wantValid: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ParseBehaviour(tt.input)
			if string(got) != tt.wantKind {
				t.Errorf("ParseBehaviour(%q) = %q; want %q", tt.input, got, tt.wantKind)
			}
			if got.Label() != tt.wantLabel {
				t.Errorf("Label() = %q; want %q", got.Label(), tt.wantLabel)
			}
			if got.Valid() != tt.wantValid {
				t.Errorf("Valid() = %v; want %v", got.Valid(), tt.wantValid)
			}
		})
	}
	if Behaviour("mystery").Valid() {
		t.Error("Behaviour(mystery).Valid() = true; want false")
	}

	useTests := []struct {
		input  string
		want   UseKind
		valid  bool
		usable bool
	}{
		{"", UseNone, true, false},
		{"none", UseNone, true, false},
		{"companion", UseCompanion, true, true},
		{" MOUNT ", UseMount, true, true},
		{"mystery", UseNone, true, false},
	}
	for _, tt := range useTests {
		got := ParseUseKind(tt.input)
		if got != tt.want || got.Valid() != tt.valid || got.Usable() != tt.usable {
			t.Errorf("ParseUseKind(%q) = %q valid=%v usable=%v; want %q/%v/%v",
				tt.input, got, got.Valid(), got.Usable(), tt.want, tt.valid, tt.usable)
		}
	}
	if UseKind("bad").Valid() {
		t.Error("UseKind(bad).Valid() = true; want false")
	}
}

func TestBehaviourChangesEmitStatusEvents(t *testing.T) {
	a := NewAnimal(Config{ID: "dog_1", Location: "forest", Behaviour: BehaviourDocile, Use: UseCompanion, Rule: NewAutomaticRule()})
	if got := a.StatusLabel(); got != "Docile" {
		t.Errorf("initial StatusLabel = %q; want Docile", got)
	}
	if got := a.StatusLabel(); got != "Docile" {
		t.Errorf("repeated StatusLabel = %q; want Docile", got)
	}

	var events []StatusEvent
	cancel := a.OnStatusChange(func(ev StatusEvent) { events = append(events, ev) })
	if cancel == nil {
		t.Fatal("OnStatusChange returned nil cancel")
	}
	if a.SetBehaviour(BehaviourDocile) {
		t.Error("SetBehaviour(same) = true; want false")
	}
	if len(events) != 0 {
		t.Errorf("events after same behaviour = %d; want 0", len(events))
	}
	if !a.SetBehaviour(BehaviourSkittish) {
		t.Fatal("SetBehaviour(skittish) = false; want true")
	}
	if len(events) != 1 {
		t.Fatalf("events after change = %d; want 1", len(events))
	}
	ev := events[0]
	if ev.AnimalID != "dog_1" || ev.Lifecycle != LifecycleWild || ev.Behaviour != BehaviourSkittish ||
		ev.Mood != MoodDocile || ev.Label != "Docile" {
		t.Errorf("event = %+v; want dog_1 wild skittish docile Docile", ev)
	}
	if ev.Type() != "animal.status_changed" {
		t.Errorf("event Type = %q; want animal.status_changed", ev.Type())
	}
	cancel()
	if !a.SetBehaviour(BehaviourDocile) {
		t.Error("SetBehaviour after cancel = false; want true")
	}
	if len(events) != 1 {
		t.Errorf("events after cancel = %d; want 1", len(events))
	}
	if got := a.StatusLabel(); got != "Docile" {
		t.Errorf("StatusLabel after change = %q; want Docile", got)
	}
	// Invalid setter input falls back to docile and nil listener is safe.
	a2 := NewAnimal(Config{ID: "x", Behaviour: "bogus"})
	if a2.Behaviour() != BehaviourDocile {
		t.Errorf("invalid behaviour = %q; want docile", a2.Behaviour())
	}
	a2.SetBehaviour(Behaviour("bogus"))
	if a2.Behaviour() != BehaviourDocile {
		t.Errorf("SetBehaviour(bogus) = %q; want docile", a2.Behaviour())
	}
}

func TestAutomaticRuleAndCaptureLifecycle(t *testing.T) {
	auto := NewAutomaticRule()
	if auto.Kind() != "automatic" {
		t.Errorf("Kind = %q; want automatic", auto.Kind())
	}
	report := auto.Report()
	if report.Progress != 1 || report.Required != 1 || !report.Complete || report.Reset {
		t.Errorf("auto Report = %+v; want 1/1 complete", report)
	}
	if got := auto.Handle(Event{Kind: TriggerFailure}); !got.Complete || got.Reset {
		t.Errorf("auto Handle(failure) = %+v; want complete no reset", got)
	}

	a := NewAnimal(Config{ID: "dog_1", Location: "forest", Behaviour: BehaviourDocile, Use: UseCompanion, Rule: auto})
	if a.Lifecycle() != LifecycleWild {
		t.Errorf("initial lifecycle = %q; want wild", a.Lifecycle())
	}
	if !a.CanCapture() {
		t.Fatal("CanCapture with automatic rule = false; want true")
	}
	var events []StatusEvent
	a.OnStatusChange(func(ev StatusEvent) { events = append(events, ev) })
	if !a.Capture() {
		t.Fatal("Capture() = false; want true")
	}
	if a.Lifecycle() != LifecycleCaptured {
		t.Errorf("lifecycle = %q; want captured", a.Lifecycle())
	}
	if got := a.StatusLabel(); got != "Captured (Docile)" {
		t.Errorf("captured StatusLabel = %q; want Captured (Docile)", got)
	}
	if a.Capture() {
		t.Error("second Capture() = true; want false")
	}
	if len(events) != 1 || events[0].Lifecycle != LifecycleCaptured || events[0].Label != "Captured (Docile)" {
		t.Errorf("capture events = %+v; want one captured event", events)
	}
	if got := a.ApplyTamingEvent(Event{AnimalID: "dog_1", Kind: TriggerReset}); got != (RuleReport{}) {
		t.Errorf("ApplyTamingEvent after capture = %+v; want zero ignored", got)
	}
}

func TestNilOrIncompleteRuleLeavesWild(t *testing.T) {
	tests := []struct {
		name string
		rule TamingRule
	}{
		{name: "nil rule", rule: nil},
		{name: "incomplete rule", rule: newIncompleteRule()},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			a := NewAnimal(Config{ID: "animal_1", Behaviour: BehaviourSkittish, Use: UseCompanion, Rule: tt.rule})
			if a.CanCapture() {
				t.Error("CanCapture = true; want false")
			}
			if a.Capture() {
				t.Error("Capture = true; want false")
			}
			if a.Lifecycle() != LifecycleWild {
				t.Errorf("lifecycle = %q; want wild", a.Lifecycle())
			}
			if got := a.ApplyTamingEvent(Event{AnimalID: "animal_1", Kind: TriggerStep, Step: "x"}); got.Complete && tt.rule == nil {
				t.Errorf("nil rule ApplyTamingEvent = %+v; want zero", got)
			}
		})
	}

	a := NewAnimal(Config{ID: "animal_1", Rule: NewAutomaticRule()})
	if got := a.ApplyTamingEvent(Event{AnimalID: "other", Kind: TriggerStep}); got != (RuleReport{}) {
		t.Errorf("wrong animal event = %+v; want zero", got)
	}
	if got := a.ApplyTamingEvent(Event{AnimalID: "animal_1", Kind: TriggerStep}); !got.Complete {
		t.Errorf("matching auto event = %+v; want complete", got)
	}
}

type incompleteRule struct{}

func newIncompleteRule() *incompleteRule { return &incompleteRule{} }
func (r *incompleteRule) Kind() string   { return "incomplete" }
func (r *incompleteRule) Report() RuleReport {
	return RuleReport{}
}
func (r *incompleteRule) Handle(Event) RuleReport { return RuleReport{} }
func (r *incompleteRule) Reset()                  {}

func TestInteractionCaptureRequiresRangeAndExplicitEdge(t *testing.T) {
	cfg := isometrickit.IsoConfig{TileW: 256, TileH: 128, Scale: 0.25}
	if got := ApproachMargin(cfg); got != 32 {
		t.Errorf("ApproachMargin = %d; want 32", got)
	}
	if got := ApproachMargin(isometrickit.IsoConfig{}); got != 8 {
		t.Errorf("zero config ApproachMargin = %d; want fallback 8", got)
	}

	animalBody := newTestBody(100, 100, 32, 32)
	near := newTestBody(110, 100, 16, 16)
	far := newTestBody(600, 600, 16, 16)
	animal := NewAnimal(Config{ID: "dog_1", Location: "forest", Behaviour: BehaviourDocile, Use: UseCompanion, Rule: NewAutomaticRule()})
	store := newFakeStore()
	ix := NewInteraction(animal, animalBody, cfg, store)

	if ix.InRange(nil) || ix.InRange(far) {
		t.Error("nil/far player reported in range")
	}
	if !ix.InRange(near) {
		t.Fatal("near player not in range")
	}
	if got := ix.CapturePrompt(near); got != "Capture animal" {
		t.Errorf("CapturePrompt near = %q; want Capture animal", got)
	}
	if got := ix.CapturePrompt(far); got != "" {
		t.Errorf("CapturePrompt far = %q; want empty", got)
	}

	// Proximity alone never captures, even over many frames.
	for range 10 {
		if res := ix.HandleInput(near, input.PlayerCommands{}); res.Captured || res.Activated {
			t.Fatalf("passive input result = %+v; want no action", res)
		}
	}
	if animal.Lifecycle() != LifecycleWild || store.AnimalCaptured("dog_1") {
		t.Fatal("animal captured without explicit interaction")
	}

	if res := ix.HandleInput(far, input.PlayerCommands{Interact: true}); res.Captured {
		t.Error("out-of-range E captured; want no-op")
	}
	ix.HandleInput(far, input.PlayerCommands{}) // release E

	if res := ix.HandleInput(near, input.PlayerCommands{Interact: true}); !res.Captured || res.Activated {
		t.Fatalf("near E result = %+v; want captured only", res)
	}
	if animal.Lifecycle() != LifecycleCaptured || !store.AnimalCaptured("dog_1") {
		t.Fatal("near E did not capture and record")
	}
	// Held E and repeated E do not capture twice.
	if res := ix.HandleInput(near, input.PlayerCommands{Interact: true}); res.Captured || res.Activated {
		t.Errorf("held E result = %+v; want no-op", res)
	}
	ix.HandleInput(near, input.PlayerCommands{})
	if res := ix.HandleInput(near, input.PlayerCommands{Interact: true}); res.Captured || res.Activated {
		t.Errorf("repeated E after capture result = %+v; want no-op", res)
	}
	if store.captureCalls != 1 {
		t.Errorf("CaptureAnimal calls = %d; want 1", store.captureCalls)
	}
	if got := ix.CapturePrompt(near); got != "" {
		t.Errorf("CapturePrompt after capture = %q; want empty", got)
	}
}

func TestInteractionCompanionActivationAndPrompt(t *testing.T) {
	cfg := isometrickit.IsoConfig{TileW: 256, TileH: 128, Scale: 0.25}
	near := newTestBody(110, 100, 16, 16)
	far := newTestBody(600, 600, 16, 16)
	animalBody := newTestBody(100, 100, 32, 32)

	tests := []struct {
		name         string
		use          UseKind
		captureFirst bool
		wantPrompt   string
		wantActivate bool
	}{
		{name: "wild companion", use: UseCompanion, captureFirst: false, wantPrompt: "", wantActivate: false},
		{name: "captured companion", use: UseCompanion, captureFirst: true, wantPrompt: "Activate companion", wantActivate: true},
		{name: "captured mount", use: UseMount, captureFirst: true, wantPrompt: "Ride mount", wantActivate: true},
		{name: "captured non-usable", use: UseNone, captureFirst: true, wantPrompt: "", wantActivate: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			animal := NewAnimal(Config{ID: "animal_1", Location: "forest", Use: tt.use, Rule: NewAutomaticRule()})
			store := newFakeStore()
			ix := NewInteraction(animal, animalBody, cfg, store)
			if tt.captureFirst {
				if !ix.TryCapture(near) {
					t.Fatal("setup TryCapture = false")
				}
				ix.HandleInput(near, input.PlayerCommands{})
			}
			if got := ix.CompanionPrompt(near); got != tt.wantPrompt {
				t.Errorf("CompanionPrompt = %q; want %q", got, tt.wantPrompt)
			}
			if got := ix.CompanionPrompt(far); got != "" {
				t.Errorf("CompanionPrompt far = %q; want empty", got)
			}
			if got := ix.TryActivateUse(near); got != tt.wantActivate {
				t.Errorf("TryActivateUse near = %v; want %v", got, tt.wantActivate)
			}
			if got := store.AnimalActive("animal_1"); got != tt.wantActivate {
				t.Errorf("store active = %v; want %v", got, tt.wantActivate)
			}
			// Activation is edge-triggered, at most once, and only in range.
			if res := ix.HandleInput(near, input.PlayerCommands{CompanionAction: true}); res.Activated {
				t.Errorf("CompanionAction after direct activation = %+v; want no-op", res)
			}
		})
	}
}

func TestHeldCompanionActionDoesNotReactivate(t *testing.T) {
	cfg := isometrickit.IsoConfig{TileW: 256, TileH: 128}
	near := newTestBody(110, 100, 16, 16)
	animalBody := newTestBody(100, 100, 32, 32)
	animal := NewAnimal(Config{ID: "dog_1", Location: "forest", Use: UseCompanion, Rule: NewAutomaticRule()})
	store := newFakeStore()
	ix := NewInteraction(animal, animalBody, cfg, store)

	if res := ix.HandleInput(near, input.PlayerCommands{Interact: true}); !res.Captured {
		t.Fatal("capture input failed")
	}
	ix.HandleInput(near, input.PlayerCommands{})
	if res := ix.HandleInput(near, input.PlayerCommands{CompanionAction: true}); !res.Activated {
		t.Fatal("companion activation failed")
	}
	if res := ix.HandleInput(near, input.PlayerCommands{CompanionAction: true}); res.Activated {
		t.Errorf("held companion action = %+v; want no-op", res)
	}
	ix.HandleInput(near, input.PlayerCommands{})
	if res := ix.HandleInput(near, input.PlayerCommands{CompanionAction: true}); res.Activated {
		t.Errorf("repeated companion activation = %+v; want no-op", res)
	}
	if store.activateCalls != 1 {
		t.Errorf("ActivateAnimal calls = %d; want 1", store.activateCalls)
	}
}

func TestSimultaneousEdgesPreferCaptureAndWildActivationNoop(t *testing.T) {
	cfg := isometrickit.IsoConfig{TileW: 256, TileH: 128}
	near := newTestBody(110, 100, 16, 16)
	animalBody := newTestBody(100, 100, 32, 32)
	animal := NewAnimal(Config{ID: "dog_1", Location: "forest", Use: UseCompanion, Rule: NewAutomaticRule()})
	store := newFakeStore()
	ix := NewInteraction(animal, animalBody, cfg, store)

	if got := ix.TryActivateUse(near); got {
		t.Error("TryActivateUse on wild animal = true; want false")
	}
	res := ix.HandleInput(near, input.PlayerCommands{Interact: true, CompanionAction: true})
	if !res.Captured || res.Activated {
		t.Errorf("simultaneous edges = %+v; want captured only", res)
	}
	if store.AnimalActive("dog_1") {
		t.Error("simultaneous edges activated animal; want not yet")
	}
}

func TestSyncInputStatePreventsInitialHeldEdges(t *testing.T) {
	cfg := isometrickit.IsoConfig{TileW: 256, TileH: 128}
	near := newTestBody(110, 100, 16, 16)
	animalBody := newTestBody(100, 100, 32, 32)
	animal := NewAnimal(Config{ID: "dog_1", Location: "forest", Use: UseCompanion, Rule: NewAutomaticRule()})
	store := newFakeStore()
	ix := NewInteraction(animal, animalBody, cfg, store)

	held := input.PlayerCommands{Interact: true, CompanionAction: true}
	ix.SyncInputState(held)
	if res := ix.HandleInput(near, held); res.Captured || res.Activated {
		t.Fatalf("held input after SyncInputState = %+v; want no action", res)
	}
	if store.captureCalls != 0 || store.activateCalls != 0 {
		t.Errorf("store calls after held frame = capture %d activate %d; want 0/0",
			store.captureCalls, store.activateCalls)
	}

	// Releasing resets the edges so a fresh edge acts normally.
	ix.HandleInput(near, input.PlayerCommands{})
	if res := ix.HandleInput(near, input.PlayerCommands{Interact: true}); !res.Captured {
		t.Fatalf("release then E = %+v; want captured", res)
	}
	ix.HandleInput(near, input.PlayerCommands{})
	companionHeld := input.PlayerCommands{CompanionAction: true}
	ix.SyncInputState(companionHeld)
	if res := ix.HandleInput(near, companionHeld); res.Activated {
		t.Fatalf("held C after SyncInputState = %+v; want no activation", res)
	}
	ix.HandleInput(near, input.PlayerCommands{})
	if res := ix.HandleInput(near, companionHeld); !res.Activated {
		t.Fatalf("release then C = %+v; want activated", res)
	}
	var nilIx *Interaction
	nilIx.SyncInputState(held)
}

func TestInteractionNilSafety(t *testing.T) {
	var ix *Interaction
	if ix.InRange(nil) || ix.CapturePrompt(nil) != "" || ix.CompanionPrompt(nil) != "" ||
		ix.TryCapture(nil) || ix.TryActivateUse(nil) {
		t.Error("nil Interaction methods should be false/empty")
	}
	if res := ix.HandleInput(nil, input.PlayerCommands{Interact: true, CompanionAction: true}); res.Captured || res.Activated {
		t.Errorf("nil interaction result = %+v; want zero", res)
	}
	animal := NewAnimal(Config{ID: "x"})
	if NewInteraction(nil, nil, isometrickit.IsoConfig{}, nil).InRange(nil) {
		t.Error("nil animal/body interaction reported range")
	}
	if NewInteraction(animal, nil, isometrickit.IsoConfig{}, nil).TryCapture(nil) {
		t.Error("nil store/body capture = true; want false")
	}
}
