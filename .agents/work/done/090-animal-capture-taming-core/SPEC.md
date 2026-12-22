# 090-animal-capture-taming-core — SPEC

## Packages & Files

- `internal/game/entity/actors/animals/` — `behaviour.go`, `rule.go`, `animal.go`, `interaction.go`, `status.go`, tests.
- `internal/game/puzzles/` — `progress.go`, `step_rule.go`, tests.
- `internal/game/world/session.go` — animal capture/active records; tests.
- `internal/engine/render/tilemap/map_data.go` — `Animals`/`Puzzles` marker parsing; tests.
- `internal/game/ui/hud/` — `animal_status.go`, `companion_prompt` support in `interaction_prompt.go`; tests.
- `internal/engine/input/commands.go` — `CompanionAction` on `KeyC`; tests.

## Contracts and Signatures

### animals: behaviour and lifecycle (`behaviour.go`, `animal.go`)

```go
type Behaviour string
const (
    BehaviourDocile   Behaviour = "docile"
    BehaviourSkittish Behaviour = "skittish"
    BehaviourHostile  Behaviour = "hostile"
)
func ParseBehaviour(value string) Behaviour // trim+lower; unknown/empty → BehaviourDocile
func (b Behaviour) Valid() bool
func (b Behaviour) Label() string // "Docile" | "Skittish" | "Hostile"

type Lifecycle string
const (
    LifecycleWild     Lifecycle = "wild"
    LifecycleCaptured Lifecycle = "captured"
)

type UseKind string
const (
    UseNone      UseKind = "none"
    UseCompanion UseKind = "companion"
    UseMount     UseKind = "mount"
)
func ParseUseKind(value string) UseKind // trim+lower; empty/unknown → UseNone
func (u UseKind) Valid() bool
func (u UseKind) Usable() bool // companion or mount only

type StatusEvent struct {
    AnimalID  string
    Lifecycle Lifecycle
    Behaviour Behaviour
    Label     string
}
func (e StatusEvent) Type() string // "animal.status_changed"

type Config struct {
    ID        string
    Location  string
    Behaviour Behaviour
    Use       UseKind
    Rule      TamingRule
}

type Animal struct {
    id, location  string
    behaviour     Behaviour
    lifecycle     Lifecycle
    use           UseKind
    rule          TamingRule
    listeners     []func(StatusEvent)
}
func NewAnimal(cfg Config) *Animal // invalid behaviour→Docile; invalid use→UseNone; wild
func (a *Animal) ID() string
func (a *Animal) Location() string
func (a *Animal) Behaviour() Behaviour
func (a *Animal) Lifecycle() Lifecycle
func (a *Animal) Use() UseKind
func (a *Animal) Rule() TamingRule
func (a *Animal) Progress() RuleReport
func (a *Animal) StatusLabel() string // wild: behaviour label; captured: "Captured (Label)"
func (a *Animal) OnStatusChange(fn func(StatusEvent)) func() // subscribe; returns cancel; nil-safe
func (a *Animal) SetBehaviour(b Behaviour) bool // emits only on real change
func (a *Animal) CanCapture() bool // wild && rule != nil && rule.Report().Complete
func (a *Animal) Capture() bool // wild→captured only when CanCapture; emits status
func (a *Animal) ApplyTamingEvent(ev Event) RuleReport // ignores non-wild / nil rule / other AnimalID
```

### animals: event-driven taming rule (`rule.go`)

```go
type TriggerKind string
const (
    TriggerStep    TriggerKind = "step"
    TriggerFailure TriggerKind = "failure"
    TriggerReset   TriggerKind = "reset"
)
type Event struct {
    AnimalID string
    Kind     TriggerKind
    Step     string
}
type RuleReport struct {
    Progress int
    Required int
    Complete bool
    Reset    bool
}
type TamingRule interface {
    Kind() string
    Report() RuleReport
    Handle(Event) RuleReport
    Reset()
}

type AutomaticRule struct{}
func NewAutomaticRule() *AutomaticRule // Kind "automatic"; Report {1,1,true,false}
```

Pseudocode `Animal.Capture`: guard `CanCapture`; `lifecycle = Captured`;
emit `StatusEvent{ID, Captured, behaviour, StatusLabel()}`.
`ApplyTamingEvent`: guard wild, non-nil rule, `ev.AnimalID` empty or equal;
return `rule.Handle(ev)`; completion never auto-captures and reset never
removes captured state.

### animals: explicit interaction (`interaction.go`)

```go
type Store interface {
    AnimalCaptured(id string) bool
    AnimalActive(id string) bool
    CaptureAnimal(id string, use UseKind, location string) bool
    ActivateAnimal(id, location string) bool
}

const DefaultStatusHoldFrames = 120
func ApproachMargin(cfg isometrickit.IsoConfig) int // TileH/4 → TileW/8 → 8

type Interaction struct {
    animal, body, cfg, store, margin
    captureHeld, activateHeld bool
}
func NewInteraction(animal *Animal, body body.Collidable, cfg isometrickit.IsoConfig, store Store) *Interaction
func (i *Interaction) Animal() *Animal
func (i *Interaction) InRange(player body.Collidable) bool // expanded rect overlap in world space
func (i *Interaction) CapturePrompt(player body.Collidable) string // "Capture animal" when wild, rule complete, in range
func (i *Interaction) CompanionPrompt(player body.Collidable) string // usable+captured+in range+not active; companion "Activate companion", mount "Ride mount"
func (i *Interaction) TryCapture(player body.Collidable) bool
func (i *Interaction) TryActivateUse(player body.Collidable) bool
type ActionResult struct { Captured, Activated bool }
func (i *Interaction) HandleInput(player body.Collidable, cmds input.PlayerCommands) ActionResult
```

Predicates (pre/act/post):
- `TryCapture`: in range, `CanCapture`, non-nil store; store record
  (`CaptureAnimal`) then `animal.Capture()`. No proximity capture; held E is
  edge-detected in `HandleInput`; repeat on captured is no-op.
- `TryActivateUse`: in range, lifecycle captured, use usable, store accepts
  activation at animal location. Non-usable/wild/active rejects, no prompt.
- `HandleInput`: update `captureHeld`/`activateHeld` from commands; dispatch at
  most one edge action per frame (capture takes precedence); held inputs never
  repeat. Companion action uses `cmds.CompanionAction`.

### puzzles: reusable progress and step rule (`progress.go`, `step_rule.go`)

```go
type Progress struct { current, required int; complete bool }
func NewProgress(required int) *Progress // required <= 0 → complete 0/0
func (p *Progress) Current() int
func (p *Progress) Required() int
func (p *Progress) Complete() bool
func (p *Progress) Advance(delta int) bool // no-op after complete; clamps at required
func (p *Progress) Reset()

type StepRule struct { kind string; steps []string; seen map[string]bool; progress *Progress }
func NewStepRule(kind string, steps ...string) *StepRule // default kind "steps"
func (r *StepRule) Kind() string
func (r *StepRule) Report() animals.RuleReport
func (r *StepRule) Handle(ev animals.Event) animals.RuleReport
func (r *StepRule) Reset()
```

`StepRule` init: unknown/empty steps ignored, deduplicated, required = count.
`Handle`: failure/reset → `Reset` and report `Reset:true`; step only advances
once for a configured unseen step while incomplete; events after completion
never change progress. `Reset` clears seen + progress.

### world: session animal records (`session.go`)

```go
type AnimalRecord struct {
    ID       string
    Location Location
    Use      animals.UseKind
    Captured bool
    Active   bool
}
func (s *Session) AnimalCaptured(id string) bool
func (s *Session) AnimalActive(id string) bool
func (s *Session) CaptureAnimal(id string, use animals.UseKind, location string) bool
func (s *Session) ActivateAnimal(id, location string) bool
func (s *Session) AnimalRecord(id string) (AnimalRecord, bool)
func (s *Session) CapturedAnimals() []AnimalRecord // sorted by ID, copied
func (s *Session) ActiveAnimalID() string
```

`NewSession` keeps existing default dog companion slot, materials, Ark, and
starts with an empty animal record map. `CaptureAnimal` rejects nil/empty ID,
invalid use, wrong current location, duplicate; stores one record. `ActivateAnimal`
requires existing captured usable record at current location and not already
active; marks previous active record inactive, marks target active, sets
companion slot `{Kind: CompanionAnimal, AnimalID: id}`. Rejections mutate
nothing. Nil session methods safe/zero.

### tilemap: generic markers (`map_data.go`)

```go
type MarkerPoint struct {
    ID         string
    X, Y       int
    Width, Height int
    Properties map[string]string
}
func (t *Tilemap) GetAnimals() []MarkerPoint // object layer "Animals"
func (t *Tilemap) GetPuzzles() []MarkerPoint // object layer "Puzzles"
```

parse layer: skip nil layer/objects; ID = property `body_id` → object `Name`
→ `<layer>_<obj.Id>`; copy all properties as strings; world rect via
`objectToWorldRect`; clamp negative width/height to 0; rect center
(point objects keep X/Y); missing layers return nil; nil tilemap safe.
Unknown props/fields are preserved, never panic.

### hud + input: status overlay, companion prompt (`ui/hud`, `input`)

```go
type VisibleStatus struct {
    AnimalID string
    Text     string
    WorldX, WorldY int // top-center of animal body
}
type StatusOverlay struct { cfg, holdFrames, entries, byID }
func NewStatusOverlay(cfg isometrickit.IsoConfig, holdFrames int) *StatusOverlay // <=0 → default
func (o *StatusOverlay) Track(animal *Animal, animalBody body.Collidable) func() // idempotent per ID; cancel untrack
func (o *StatusOverlay) Update(player body.Collidable)
func (o *StatusOverlay) Labels() []VisibleStatus // deterministic insertion order

type AnimalStatusLabel struct { X, Y float32; Text string }
type AnimalStatusSource func() []AnimalStatusLabel
type AnimalStatusHUD struct { source, font }
func NewAnimalStatusHUD(source AnimalStatusSource, fontText *font.FontText) *AnimalStatusHUD
func (h *AnimalStatusHUD) Draw(screen *ebiten.Image) // placeholder dark box + text above anchor

// interaction_prompt.go keeps E default, adds:
func NewCompanionPromptHUD(source InteractionPromptSource, fontText *font.FontText) *InteractionPromptHUD // [C]
// PlayerCommands gains CompanionAction bool read from KeyC.
```

Overlay rule: status event sets hold expiry; `Update` marks visible when
in-range OR hold active (decrementing hold per update); text refreshed from
animal; leaves hidden once out of range and hold expired. Duplicate Track for
same ID never adds a second label; nil body/player safe.

## Test Plan (Red → Green, table-driven)

1. `animals/animal_test.go` — behaviour parse/label; status listener emits on
   change only, cancel works, no listener safe; nil rule stays wild; auto rule
   completes without steps; capture requires explicit `Capture()` and rule
   completion; captured label; `ApplyTamingEvent` ignores wrong ID/captured.
2. `animals/interaction_test.go` — range overlap with IsoConfig margins;
   prompts; passive proximity never captures; `E` edge captures auto animal;
   held `E`/repeated press no-op; companion key activation only usable/captured
   in range, non-usable no prompt; simultaneous edges capture only.
3. `puzzles/progress_test.go` — progress cap/reset/complete; step rule
   configured steps, unknown/duplicate events, completion once, failure/reset,
   reset after capture does not change lifecycle.
4. `world/session_animals_test.go` — empty records; capture validation/location;
   activation usable/captured/wrong-location/duplicate; active switching;
   records persist on same session; plus integration with `animals.Interaction`
   using session as store.
5. `tilemap/map_data_test.go` — hidden `Animals`/`Puzzles`, world scaling and
   rect-center, ID fallbacks, preserved unknown props, negative rect clamp,
   missing layers/nil map.
6. `hud/animal_status_test.go` + `interaction_prompt_test.go` — overlay approach/
   status-change expiry/out-of-range clear/duplicates; HUD draw headless with
   nil/font/no labels; companion prompt `[C]` formatting and draw.
7. `input/commands_test.go` — KeyC maps to `CompanionAction`; existing keys
   unchanged.
8. Existing `go test ./...` regression including session/Ark/dog/cow/scene.

## Mocks / Contracts

- No engine contract changes; no shared mock generation needed.
- `animals.Store` is a game-local interface; `*world.Session` implements it.
- Headless body fixtures use `bodyphysics.NewCollidableBodyFromRect`; no
  `ebiten.RunGame`, no sleeps, no timers.
