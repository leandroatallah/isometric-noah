# 091-dog-tutorial-capture — SPEC

## Packages & Files

- `internal/game/world/session.go` — empty initial companion slot; dog activation uses default dog slot.
- `internal/game/entity/actors/animals/interaction.go` — input held-state sync for scene starts.
- `internal/game/entity/actors/npcs/` — `animal_marker.go` (Tiled `Animals` parsing) and `wild_dog.go` (docile wandering dog actor).
- `internal/game/scenes/phases/isometric/` — `animals.go` (map animal runtime/HUD sources), `scene.go` (HUD + actor wiring), tests.
- `assets/tilemap/noah-forest/noah-forest.tmj` — forest-end `Animals` dog marker.
- Tests updated/added in `world`, `animals`, `npcs`, `scenes/phases/isometric`, `app`.

## Contracts and Signatures

### Session lifecycle (`world/session.go`) [AC-1, AC-5, AC-6]

```go
const CompanionNone CompanionKind = ""
func DefaultCompanionSlot() CompanionSlot // {Kind: CompanionDog} (post-capture/rejoin default)
func NewSession() *Session // companion: zero CompanionSlot (no active companion)
func (s *Session) Companion() CompanionSlot // nil -> zero slot
func (s *Session) SetCompanion(slot CompanionSlot) // empty Kind clears to zero slot
func (s *Session) ActivateAnimal(id, location string) bool
```

- Fresh session: no animal records, `ActiveAnimalID()==""`, `Companion()==CompanionSlot{}`.
- `ActivateAnimal`: existing validation unchanged; for `id == DogCompanionID` set
  companion `{Kind: CompanionDog}`, otherwise `{Kind: CompanionAnimal, AnimalID: id}`.
- `CaptureAnimal` unchanged. Dog tutorial marker uses `body_id="dog_0"`
  (`DogCompanionID`), location `"forest"`.

### Animal input sync (`animals/interaction.go`) [AC-4, AC-8]

```go
func (i *Interaction) SyncInputState(cmds input.PlayerCommands)
```

- Sets `captureHeld = cmds.Interact` and `activateHeld = cmds.CompanionAction`
  without firing actions. Used on scene start so held keys do not repeat.

### Tiled animal marker parsing (`npcs/animal_marker.go`) [AC-2, AC-3, AC-6, edge]

```go
type MapAnimalSpec struct {
    ID, Location string
    Kind         string // "dog"
    Behaviour    animals.Behaviour
    Use          animals.UseKind
    Rule         animals.TamingRule
    WanderRadius float64
    X, Y         int
}
func ParseMapAnimalMarker(marker tilemap.MarkerPoint, location string) (MapAnimalSpec, bool)
```

Properties (all Tiled string properties):
- `body_id` (MarkerPoint.ID) required non-empty.
- `animal_type`: case-insensitive `"dog"` only; unknown/empty -> skip.
- `behaviour`: `animals.ParseBehaviour` (unknown/empty -> Docile).
- `use`: case-insensitive `none|companion|mount`; unknown/empty -> skip.
- `taming_rule`: `"automatic"` only; other/empty -> skip.
- `wander_radius`: positive integer world pixels; missing/non-integer/non-positive -> skip.
- Malformed marker returns `(zero, false)`; caller logs and continues (never fatal).

### Docile wild dog actor (`npcs/wild_dog.go`) [AC-3, AC-4, AC-5, AC-8]

```go
type WildDogConfig struct {
    ID, Location string
    Behaviour    animals.Behaviour
    Use          animals.UseKind
    Rule         animals.TamingRule
    WanderRadius float64
    X, Y         int
}
type WildDogNPC struct {
    *isoactor.IsoCharacter
    animal       *animals.Animal
    interaction  *animals.Interaction
    // wander: home foot anchor, radius, seeded rng, speed/timers/velocity
    // callbacks: onActivate, onFrame
}
func NewWildDogNPC(ctx *app.AppContext, cfg isometrickit.IsoConfig, spec WildDogConfig, store animals.Store) (*WildDogNPC, error)
func (d *WildDogNPC) Animal() *animals.Animal
func (d *WildDogNPC) Interaction() *animals.Interaction
func (d *WildDogNPC) SetOnActivated(fn func())
func (d *WildDogNPC) SetOnFrame(fn func(player body.Collidable))
func (d *WildDogNPC) SetRandomSeed(seed int64)
func (d *WildDogNPC) WanderRadius() float64
func (d *WildDogNPC) HomeFoot() (x, y int)
func (d *WildDogNPC) Moving() bool
func (d *WildDogNPC) Update(space body.BodiesSpace) error
```

Pseudocode `Update`:
1. Look up current player body from `ActorManager` primary.
2. Call `onFrame(player)` (updates shared status overlay).
3. If player: `res := interaction.HandleInput(player, input.CommandsReader())`.
   On `res.Activated` and not already activated: mark activated, rest, call
   `onActivate()`, return nil.
4. Wander inside authored radius: seeded idle/walk timers and 8-way screen
   directions; when beyond radius head home. After character update clamp foot
   anchor inside home radius (`radius-1` when >1) and rest on clamp.
5. Captured lifecycle uses same docile wander; no attacks/failure/reset calls.
6. If store already reports animal captured, construct captured lifecycle so
   forest re-entry restores captured dog at map spot.

### Scene runtime + HUD wiring (`scenes/phases/isometric/animals.go`, `scene.go`) [AC-2..AC-9]

```go
type Scene struct {
    *isometricphasescene.IsoPhaseScene
    runtime *animalRuntime
}
```

`NewIsometricPhaseScene*` returns `*Scene` (embedded kit methods unchanged).
`animalRuntime` owns `animals.StatusOverlay`, map animal entries, session, and
the kit scene accessor. Sources:
- `statusLabels() []gamehud.AnimalStatusLabel`: overlay labels projected with
  `IsoConfig.WorldToScreenF` and camera transform.
- `capturePrompt() (string, bool)`: first tracked map animal
  `Interaction().CapturePrompt(player)`.
- `companionPrompt() (string, bool)`: first tracked map animal
  `Interaction().CompanionPrompt(player)`.

`initSceneActors`:
- Existing NPCs/items/exits/landmarks unchanged.
- `runtime.initAnimals(ts)` after location sync:
  - parse `tm.GetAnimals()`; skip malformed with `log.Printf`.
  - skip marker if `session.AnimalActive(id)` or (dog ID and companion slot is
    `CompanionDog`); suppress wild marker after activation.
  - construct `WildDogNPC`, add to physics space + ActorManager, track status
    overlay, set frame/activation callbacks.
- Activation callback: untrack overlay, remove map dog from runtime/space
  (RemoveBody) and ActorManager, then call `spawnCompanion`.
- `spawnCompanion`: existing dog spawn only when
  `session.Companion().Kind == world.CompanionDog`; skip if a companion dog is
  already registered; spawn near player at current location.
- HUD DrawOver: existing resource/ark/generic interaction/throw charge plus
  capture prompt `[E] Capture animal`, companion prompt `[C] Activate
  companion`, animal status labels.

### Map authoring [AC-2, AC-7]

`assets/tilemap/noah-forest/noah-forest.tmj`:
- Add hidden-able object layer `Animals` (id 9) with one point object:
  Tiled coords `x=3200, y=704` -> world `(6400, 704)` at forest end; object id
  281.
- String properties: `body_id=dog_0`, `animal_type=DOG`, `behaviour=docile`,
  `use=companion`, `taming_rule=automatic`, `wander_radius=96`.
- Hub map unchanged (cow only, no `Animals`). Forest `NPCs` stays empty; return
  exit gating unchanged from 089/093.

## Test Plan (pre / act / post)

| AC | Pre | Act | Post |
|---|---|---|---|
| 1 | `NewSession()` | read companion/animals | empty companion slot, no records, no dog spawned on hub/forest start |
| 2 | map load / parser | parse forest `Animals` + hub map | 1 dog marker world `(6400,704)`, docile/companion/automatic/radius 96; hub cow unchanged |
| 3 | fresh forest scene, wild dog | 600 updates seeded | remains `Docile`, walks+rests, foot stays within radius/reset home and map bounds; no reset/failure |
| 4 | player near dog, no input | passive frames; then E edge | proximity never captures; prompt `Capture animal`; label `Docile`; E captures in session, label `Captured (Docile)` |
| 5 | captured dog in range, release E | C edge | companion prompt `Activate companion`; active record+CompanionDog slot; map dog removed; single companion dog near player; follow triggers when player far |
| 6 | captured/unactivated session; active session | fresh forest scene; hub/forest/ark scenes | pre-activation: captured dog at map spot, no companion; post: no wild marker, exactly one companion near Noah everywhere |
| 7 | Ark incomplete / complete | hub forest exit prompt + E route | locked prompt/no route until complete; then travels to forest |
| 8 | wild dog in range | C edge; held E/C frames; out-of-range E | wild C no-op; held keys never repeat capture/activation; out-of-range E no-op; non-usable activation no-op (core) |
| 9 | scene near/captured/active | DrawOver + HUD sources | status label/prompt sources update on capture/activation; placeholder HUD draws headless |
| 10 | full suite | `go test ./...` + lint | all story + harvest/Ark/throw/cow/platformer/beatemup regressions pass |

Edge tests: malformed marker properties (`animal_type`, `taming_rule`, `use`,
`wander_radius`) return false and forest start remains safe when marker missing.
Nil safety for runtime/prompt sources/draw.

## Mocks / Contracts

- No new engine contracts; no shared mock generation. Reuse real `space.Space`,
  `actors.Manager`, `bodyphysics` fixtures, and fake input via
  `input.CommandsReader` with cleanup. No `ebiten.RunGame`, no sleeps.
