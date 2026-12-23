# 094-tameable-animal-puzzle — SPEC

## Packages & Files

- `internal/engine/input/commands.go` — `Call` (`KeyF`), `Shout` (`KeyG`).
- `internal/game/entity/actors/animals/` — `mood.go` (new), `behaviour.go`, `animal.go`, `rule.go`, `interaction.go`, `status.go`, tests.
- `internal/game/puzzles/step_rule.go` — `NextStep()`, `Restore()`.
- `internal/game/world/session.go` — per-animal progress store; tests.
- `internal/game/entity/actors/npcs/` — `animal_marker.go` (`cow`/`call` schema), `wild_cow.go` (new), `wild_dog.go` (no-op call/hint), `cow.go` (shared cow character helper), tests.
- `internal/game/scenes/phases/isometric/animals.go`, `scene.go` — cow runtime, prompts, tutorial, tests.
- `internal/game/ui/hud/interaction_prompt.go` — hint HUD without key; tests.
- `assets/tilemap/noah-forest/noah-forest.tmj` — cow `Animals` marker.
- `internal/game/app/map_routing_test.go` — forest animal count and cow marker assertions.

## Contracts and Signatures

### Input (`input/commands.go`) [AC-2]

```go
type PlayerCommands struct { /* existing */ Call bool; Shout bool }
Call:  isKeyPressed(ebiten.KeyF)
Shout: isKeyPressed(ebiten.KeyG)
```

No other key changes. Tests fake input via `input.CommandsReader`.

### Mood (`animals/mood.go`, `animal.go`, `behaviour.go`, `interaction.go`, `status.go`) [AC-3, AC-5, AC-7, AC-8]

```go
type Mood string
const (
    MoodDocile   Mood = "docile"
    MoodStressed Mood = "stressed"
    MoodHostile  Mood = "hostile"
)
func (m Mood) Valid() bool
func (m Mood) Label() string // "Docile" | "Stressed" | "Hostile"

type Config struct {
    ID, Location string
    Name         string // optional noun for prompts; "" -> generic "animal"
    Behaviour    Behaviour
    Mood         Mood // "" / invalid -> MoodDocile
    Use          UseKind
    Rule         TamingRule
}
type StatusEvent struct { AnimalID string; Lifecycle Lifecycle; Behaviour Behaviour; Mood Mood; Label string }

func (a *Animal) Mood() Mood            // nil -> MoodDocile
func (a *Animal) SetMood(m Mood) bool   // invalid -> MoodDocile; emits only on real change
func (a *Animal) Name() string          // nil -> ""
```

- `NewAnimal` starts `lifecycle=wild`, `mood=cfg.Mood` (default docile). `Capture()` sets no mood change; captured cow stays docile.
- `StatusLabel()`: wild -> `Mood().Label()`; captured -> `"Captured (" + Mood().Label() + ")"`. If wild and rule report has `Required > 0 && !Complete`, append `" · Calm <Progress>/<Required>"`.
  - Dog (automatic, complete): `"Docile"`, `"Captured (Docile)"` (unchanged).
  - Cow: `"Docile · Calm 0/3"`, `"Stressed · Calm 1/3"`, `"Hostile · Calm 0/3"`, `"Captured (Docile)"`.
- `Interaction` prompts use `animal.Name()`: capture prompt `"Capture <name>"` when `Name != ""`, else `"Capture animal"`. Cow sets `Name="cow"` -> `"Capture cow"`. Other prompts unchanged.

### Step rule extension (`puzzles/step_rule.go`) [AC-4, AC-8, AC-9]

```go
func (r *StepRule) NextStep() (string, bool) // first configured step not yet seen, authored order; false if complete
func (r *StepRule) Restore(progress int)     // marks first min(progress, required) authored steps seen and advances progress; ignores <=0, >required clamps
```

Keep `order []string` of valid unique steps at construction. Existing `Handle`/`Report`/`Reset` behaviour unchanged.

### Session progress (`world/session.go`) [AC-8, AC-9]

```go
func (s *Session) AnimalProgress(id string) int        // 0 for nil/unknown/empty
func (s *Session) SetAnimalProgress(id string, progress int) bool // rejects nil session, empty id, progress < 0; stores entry
func (s *Session) ClearAnimalProgress(id string)       // delete entry; nil/empty safe
```

`CaptureAnimal` deletes any progress for that id on success. Existing capture/activation semantics unchanged. Rejections mutate nothing.

### Tiled marker (`npcs/animal_marker.go`) [AC-6]

```go
type MapAnimalSpec struct {
    ID, Location string
    Kind         string // "dog" | "cow"
    Name         string // "" for dog, "cow" for cow
    Behaviour    animals.Behaviour
    Use          animals.UseKind
    Rule         animals.TamingRule
    WanderRadius float64
    AwarenessRadius int
    SpookRadius     int
    ResetX, ResetY  int
    HasReset        bool
    X, Y            int
}
```

Parsing:
- `body_id` non-empty required.
- `animal_type`: case-insensitive `dog` or `cow`; other/empty -> skip.
- `behaviour`: `animals.ParseBehaviour`; `use`: `none|companion|mount`; invalid/empty -> skip.
- `taming_rule`: `automatic` (dog only) or `call` (cow only). Wrong pair -> skip.
- `dog`: existing rules unchanged (`automatic`, required positive `wander_radius`); `Name=""`.
- `cow`: `call_steps` comma-separated, trimmed; empty or zero valid steps -> skip; `Rule = puzzles.NewStepRule("call", steps...)`. `awareness_radius` and `spook_radius` positive integers with `spook_radius < awareness_radius`; invalid/missing -> skip. `reset_x`, `reset_y` optional integers; if both present and `>= 0` -> `HasReset=true`. `wander_radius` optional and ignored for cow (cow stays at its reset point).
- Malformed marker returns `(zero, false)`; caller logs and continues.

### Cow actor (`npcs/wild_cow.go`) [AC-3..AC-9]

Extract cow character setup from `NewCowNPC` into an unexported helper reused by both; hub `CowNPC` behaviour unchanged (decorative wander).

```go
const (
    CowKnockbackFrames = 12
    CowKnockbackStepPx = 2 // world pixels per frame away from the cow
)
type WildCowConfig struct {
    ID, Location, Name string
    Behaviour animals.Behaviour
    Use       animals.UseKind
    Rule      animals.TamingRule
    AwarenessRadius, SpookRadius int
    ResetX, ResetY int
    X, Y int
}
type WildCowNPC struct {
    *isoactor.IsoCharacter
    animal *animals.Animal
    interaction *animals.Interaction
    // player lookup, reset point (world top-left), radii, callHeld/shoutHeld,
    // calmHold, stagger frames + direction, callbacks
}
func NewWildCowNPC(ctx *app.AppContext, cfg isometrickit.IsoConfig, spec WildCowConfig, store animals.Store) (*WildCowNPC, error)
func (c *WildCowNPC) Animal() *animals.Animal
func (c *WildCowNPC) Interaction() *animals.Interaction
func (c *WildCowNPC) SetOnApproach(fn func()); SetOnCapture(fn func()); SetOnFrame(fn func(body.Collidable))
func (c *WildCowNPC) ResetPoint() (x, y int)
func (c *WildCowNPC) CallPrompt(player body.Collidable) string // "Call cow" when wild, stressed, in awareness and not in spook, rule incomplete
func (c *WildCowNPC) Hint(player body.Collidable) string       // "Back away from the cow!" when wild, hostile, in awareness
func (c *WildCowNPC) Update(space body.BodiesSpace) error
```

Construction:
- Build animal with `Name=spec.Name`, `Behaviour`, `Use`, `Rule`, `MoodDocile`; reset point = `(spec.ResetX, spec.ResetY)` when set, else spawn `(spec.X, spec.Y)`.
- `store.AnimalCaptured(id)`: if rule supports `Restore`, restore to required; call `animal.Capture()`; spawn captured at reset point, docile.
- Else if rule supports `Restore` and `store.AnimalProgress(id) > 0`: restore that progress (partial progress survives re-entry).
- Sync held call/shout/capture/activate keys from `input.CommandsReader()` like `WildDogNPC`.

Distances use existing `footGap`/`bodyFoot` world pixel gap between cow foot and player foot. `awareness = d <= AwarenessRadius`, `spook = d <= SpookRadius`. Call range equals awareness radius. Dash check: type-assert player to `interface{ State() actors.ActorStateEnum }`; dashing when `State() == kitstates.StateDashing`.

`Update` pseudocode (wild only; captured skips mood/failure/call and only handles input/callbacks):
1. Resolve player. Read commands (`Call`, `Shout`); compute `callEdge`/`shoutEdge`; store held state.
2. Advance active knockback: move player `CowKnockbackStepPx` along stored away vector via `SetPosition` + `RefreshCollisions`, clamp inside `space.GetTilemapDimensionsProvider()` bounds when present; on last frame call `SetImmobile(false)` on player when supported.
3. If wild and player != nil and not `Immobile()`:
   - `complete := rule complete`; `fail := awareness && !complete && (spook || dashing || shoutEdge)`. A complete tame cow ignores spook/dash/shout so Noah can walk in and press `E`.
   - If `fail` and mood != `MoodHostile` -> `failAttempt(player, space)`.
   - Else by mood:
     - `Docile`: if `awareness && !calmHold && !complete` -> `SetMood(Stressed)`.
     - `Stressed`: if `!awareness || complete` -> `SetMood(Docile)`; else if `callEdge` -> `call()`.
     - `Hostile`: if `!awareness` -> `SetMood(Docile)`.
   - If `!awareness` -> `calmHold = false`.
   - `call()`: if rule complete -> no-op; `step, ok := rule.NextStep()`; if ok -> `animal.ApplyTamingEvent(Event{AnimalID: id, Kind: TriggerStep, Step: step})`, then `store.SetAnimalProgress(id, animal.Progress().Progress)`, `SetMood(Docile)`, `calmHold = true`. (Only the cow's `Update` emits cow events; quiet no-op when docile/out of range/hostile/complete/captured.)
   - `failAttempt(player, space)`: `ApplyTamingEvent(TriggerFailure)`; if store != nil -> `ClearAnimalProgress(id)`; `SetMood(Hostile)`; cow `SetPosition(reset)` + `RefreshCollisions` + halt; `calmHold=false`; start knockback: away vector = normalised world gap from reset foot to player foot (zero -> `(1,0)`), set `stagger = CowKnockbackFrames`, root player with `SetImmobile(true)` if supported.
   - `res := interaction.HandleInput(player, cmds)`; on `res.Captured`: cow stays at reset point docile, call `onCapture()`, session progress already cleared by `CaptureAnimal`.
4. Call `onFrame(player)`, halt cow, advance character.

Callbacks: `onApproach` runs once when Noah first enters awareness while wild; `onCapture` once on capture. Rooting during knockback uses `GetCharacter().SetFreeze(true)` for `CowKnockbackFrames` then `SetFreeze(false)` when the player exposes it.

`WildDogNPC` gains `CallPrompt(body.Collidable) string` and `Hint(body.Collidable) string` returning `""`, so one runtime interface covers both.

### Scene runtime, HUD, tutorial (`scenes/phases/isometric`, `ui/hud`) [AC-7, AC-9, AC-11]

- `mapAnimalEntry` holds a small local interface `mapAnimal` (`Animal`, `Interaction`, `CallPrompt`, `Hint`, `SetOnFrame`, `SetOnCapture`, body/actor methods used today). `initAnimals` builds `WildDogNPC` for `dog` and `WildCowNPC` for `cow`.
- Cow entry: track status overlay; `SetOnFrame` updates overlay; `SetOnApproach` shows once the cow tutorial dialogue and marks cow tutorial active; `SetOnCapture` sets banner `"Great job! Cow captured!"`, 180 frames, hides cow tutorial rows.
- Dialogue (once, on first cow awareness entry):
  - `"A skittish cow. It stays calm while you are far."`
  - `"Walk in slowly: it gets stressed. Press F to call and calm it."`
  - `"Call 3 times, step back between calls, then press E to capture."`
  - `"Press G to shout: it will startle the cow. Dash or get too close and it runs."`
- Cow tutorial rows while cow tutorial active, cow wild, and cow present: `"Watch the cow's mood"` (done when approach seen), `"Call the cow [F] (n/3)"` (done when rule complete; `n` from live progress), `"Capture the cow [E]"` (done when captured). Rows clear when captured. Dog rows unchanged and still come first.
- Runtime sources: `callPrompt() (string, bool)` returns first entry `CallPrompt(player)`; `hint() (string, bool)` returns first entry `Hint(player)`. `capturePrompt`/`companionPrompt` keep iterating all entries.
- HUD: add `NewKeyedPromptHUD(actionKey string, source InteractionPromptSource, fontText *font.FontText) *InteractionPromptHUD` for explicit keys and `NewAnimalHintHUD(source InteractionPromptSource, fontText *font.FontText) *InteractionPromptHUD` that draws the bottom-center box with plain text (no `[key]` prefix). Scene `DrawOverlay` adds `callPromptHUD` with key `"F"` (`[F] Call cow`) and `animalHintHUD` (`Back away from the cow!`). Existing capture prompt renders `[E] Capture cow`.

### Map authoring [AC-1, AC-6]

`assets/tilemap/noah-forest/noah-forest.tmj` `Animals` layer adds one point object (id 282, name `ForestCow`, Tiled `x=1800, y=900` -> world `(3600,900)`):
- `body_id=cow_0`, `animal_type=COW`, `behaviour=skittish`, `use=mount`, `taming_rule=call`, `call_steps=call_1,call_2,call_3`, `awareness_radius=192`, `spook_radius=64`, `reset_x=3600`, `reset_y=900`.
- Bump `nextobjectid` to 283. Dog marker, hub map, exits, phases, routing unchanged.

## Test Plan (pre / act / post)

| AC | Pre | Act | Post |
|---|---|---|---|
| 1 | forest map load | spawn forest scene, hub scene | cow + dog only in forest; hub cow decorative; phases/routes unchanged |
| 2 | commands reader | F, G, held keys, existing keys | `Call`/`Shout` set only on F/G; others unchanged |
| 3 | cow docile far; move into awareness; call; dash/shout/spook; leave | Update frames | moods Docile->Stressed->Docile / Hostile->Docile; status events on change only |
| 4 | stopped cow, player in awareness, stressed | F edge frames; docile/out-of-range/hostile/complete/captured F; held F | progress 0->1->2->3, complete once; no advance while still inside after a call until leave+re-enter; each rejected call no-op |
| 5 | stressed cow, player in awareness | dash state, spook entry, G edge | `TriggerFailure`, progress 0, cow back at reset point, hostile, player pushed away + immobile for 12 frames, no capture/death; leaves awareness -> docile, retry works |
| 6 | marker table + forest map | parse dog/cow/valid/malformed | cow spec fields; malformed/missing steps/bad radii skipped; dog unchanged |
| 7 | runtime near/stressed/hostile/complete/captured | HUD sources + DrawOver headless | label texts, `[F] Call cow`, `[E] Capture cow`, back-away hint, cow tutorial dialogue once + rows progress/clear |
| 8 | forest scene, partial progress saved | scene swap/re-entry; capture with E | progress restored; capture records session, clears progress, label `Captured (Docile)`, no further failure |
| 9 | captured in session | fresh forest scene | cow spawns captured calm at reset point, no wild rule restart; `use=mount` in record; C activation stays generic |
| 10 | table-driven tests | unit + scene frames | deterministic, no sleeps |
| 11 | full suite | forest cow marker, mood/call/failure/knockback/reset/persistence, existing dog/Ark/cow/throw/platformer/beatemup regressions | `go test ./...` + `golangci-lint run ./...` pass |

## Mocks / Contracts

- No engine contract changes; no shared mock generation. Reuse `wildDogTestStore`-style local store or real `world.Session`, `space.NewSpace`, `bodyphysics` fixtures, fake input via `input.CommandsReader` with cleanup. No `ebiten.RunGame`, no sleeps.
