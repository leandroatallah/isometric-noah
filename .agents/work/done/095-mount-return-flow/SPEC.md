# 095-mount-return-flow — SPEC

## Packages & Files

- `internal/game/world/session.go`, `session_animals_test.go`, `session_test.go`
  — home/activated record fields, clear active, farm homing and roster queries,
  cow return mount requirement and capture reset.
- `internal/game/entity/actors/player/noah.go` (or new `mounted.go`), tests
  — slow mounted movement, composite cow+rider draw, no extra body/actor.
- `internal/game/entity/actors/npcs/wild_cow.go`, `wild_cow_test.go`
  — captured cow activation callback (`SetOnActivated`), input handling while
  captured.
- `internal/game/entity/actors/npcs/farm_animal.go` (new), tests
  — wandering owned farm dog/cow with captured `animals.Animal` and interaction.
- `internal/game/scenes/phases/isometric/scene.go`
  — farm homing, roster spawning, mount sync, companion suppression, gated
  forest → hub cow return exit.
- `internal/game/scenes/phases/isometric/animals.go`, tests
  — skip owned/active map markers, generalized activation (dog companion or
  mounted player), farm roster runtime, one-shot cow homecoming feedback,
  tutorial task fix for cleared active state.
- `assets/tilemap/kenney-isometric-farm/kenney-isometric-farm.tmj`
  — remove decorative COW NPC; add `farm_dog`/`farm_cow` SpawnPoints.
- `assets/tilemap/noah-forest/noah-forest.tmj`
  — add `Ride the cow home` locked prompt to the hub exit; correct cow marker
  authored position to `(1800,900)` (world `(3600,900)`).
- `internal/game/app/map_routing_test.go`
  — hub map assertions for removed NPC and new spawn markers.
- No changes to Ark site/delivery, cow gating, save/load, or new species.

## Contracts and Signatures

### Session (`world/session.go`) [AC-3, AC-5, AC-6, AC-7]

```go
type AnimalRecord struct {
    ID, Location string-like // existing types unchanged: ID string, Location Location
    Use       animals.UseKind
    Captured  bool
    Active    bool
    Activated bool // ever activated; survives ClearActiveAnimal
    Homed     bool // belongs to the farm roster
}

const CowMountID = "cow_0"

func (s *Session) ClearActiveAnimal() (id string, ok bool)
func (s *Session) CowReturnRequiresMount() bool
func (s *Session) ResetAnimalCapture(id string) bool
func (s *Session) HomeAtFarm() []AnimalRecord // newly homed records, ID-sorted
func (s *Session) AnimalActivated(id string) bool
func (s *Session) AnimalHomed(id string) bool
func (s *Session) HomedAnimals() []AnimalRecord // defensive sorted copies
```

- `ActivateAnimal(id, location)` unchanged acceptance rules, and sets
  `record.Activated = true` on success. Switching active clears other `Active`
  flags only; never clears `Activated`/`Homed`/`Captured`.
- `ClearActiveAnimal`: clears every record `Active`, `activeAnimal=""`,
  `companion={}`; returns previous active ID and bool. Nil-safe.
- `CowReturnRequiresMount`: true only when `cow_0` is captured, uses mount,
  is not active/mounted, and is not homed; used to gate forest → hub travel.
- `ResetAnimalCapture(id)`: nil/empty/unknown safe; clears active selection if
  the record was active/selected, deletes the record and saved taming
  progress, returns whether it existed. Idempotent.
- `HomeAtFarm`: nil-safe; detects whether an un-homed captured `cow_0` was
  active/mounted before clearing active, then calls `ClearActiveAnimal`; for
  every other captured record sets `Homed=true`, `Location=LocationHub`;
  returns copies that transitioned `Homed false -> true` in ID order. An
  un-homed cow that was not mounted is removed via `ResetAnimalCapture`
  instead of homed. Repeat calls return empty.
- `HomedAnimals`: nil-safe; returns captured+`Homed` records sorted by ID;
  mutate returned slice must not affect session.
- Replace `TransferActiveAnimalsToFarm` production usage with `HomeAtFarm`;
  update/replace its old tests for new semantics.

### Mounted player (`player/noah.go` / `mounted.go`) [AC-1..AC-3, AC-8]

```go
const MountScreenSpeed = 0.9 // NoahScreenSpeed is 1.45

func (p *NoahPlayer) SetMounted(bool) // idempotent
func (p *NoahPlayer) Mounted() bool
```

- `SetMounted(true)` sets `Mounted()==true` and `SetScreenSpeed(MountScreenSpeed)`;
  false restores `NoahScreenSpeed`; vertical speed factor unchanged.
- Composite visual: `NoahPlayer` owns cow mount frame/character rendering
  (loads existing `assets/entities/npcs/cow.json` sprites), syncs cow animation
  direction/state to player movement, and returns a single composited image
  from `Image()` with cow underneath and Noah offset as rider. `ImageOptions`/
  `UpdateImageOptions` anchor the composite's bottom-center to the player
  body's projected foot. No extra `ActorManager` entry, body, collider, or
  steering; depth sort remains the player's existing `IsoDepthFoot`.
- `SetMounted(false)` returns the normal Noah frame. Safe before/after spawn;
  nil-safe methods.

### Wild cow activation (`npcs/wild_cow.go`) [AC-1, AC-4]

```go
func (c *WildCowNPC) SetOnActivated(fn func())
```

- Track `activated bool`; add `onActivate func()`.
- When captured (not wild) and player present, still edge-detect
  `interaction.HandleInput(player, cmds)` each `Update` (currently only wild
  path runs). On `res.Activated` once: set `activated=true`, halt, invoke
  `onActivate`, return nil/halt like wild dog behavior.
- Wild behavior/capture rules unchanged; prompts unchanged (`Ride mount`).
- Add `SyncInputState` at construction already exists via interaction.

### Farm animal actor (`npcs/farm_animal.go`, new) [AC-4, AC-6, AC-7, AC-8]

```go
type FarmAnimalConfig struct {
    ID, Name, Kind string // Kind: "dog" | "cow"
    Use            animals.UseKind
    Location       string // "hub"
    X, Y           int
}
type FarmAnimalNPC struct { /* embeds *isoactor.IsoCharacter */ }
func NewFarmAnimalNPC(ctx *app.AppContext, cfg isometrickit.IsoConfig,
    spec FarmAnimalConfig, store animals.Store) (*FarmAnimalNPC, error)
func (f *FarmAnimalNPC) Animal() *animals.Animal
func (f *FarmAnimalNPC) Interaction() *animals.Interaction
func (f *FarmAnimalNPC) SetOnActivated(fn func())
func (f *FarmAnimalNPC) SetOnFrame(fn func(body.Collidable))
```

- Loads `dog.json` for `"dog"` or `cow.json` for `"cow"` using the shared
  character setup (no player skills, max speed 0). Unknown kind returns error.
- Wanders deterministically inside radius `96` around spec X,Y (local seeded
  RNG from ID/X/Y; idle/walk timers; no time/global random); renders with
  idle/walk states. Position clamp via existing `clampBodyPosition`.
- Builds captured `animals.Animal` (`AutomaticRule`, `MoodDocile`,
  `SetStatusLabel` returning `"At farm"`), calls `Capture()`, and an
  `animals.Interaction` with `SetRangePx(FarmInteractRadius=96)` and store.
  `SyncInputState` at construction.
- Update: wander, then `interaction.HandleInput`; on `Activated` once trigger
  callback; advance character. Non-usable `UseNone` yields no prompt/action.
- Runtime considers this actor an `animalNPC` entry for prompts/status overlay.

### Scene wiring and runtime (`scenes/phases/isometric`) [AC-1..AC-8]

- `initSceneActors`: in hub call `newlyHomed := session.HomeAtFarm()` before
  spawning actors (clears active, homes captured records, resets an unmounted
  un-homed cow). Outside hub do not home.
- Forest hub exit: wrap the `target_location == "hub"` exit in
  `world.NewGatedExit` when current location is forest, open iff
  `!session.CowReturnRequiresMount()`. Locked prompt is `Ride the cow home`;
  pressing it does not route or reset capture. Mounting the captured cow
  unlocks live; any direct hub entry without mounting still resets the cow
  through `HomeAtFarm` as a fallback.
- `runtime.initAnimals`: skip map animal marker when `session.AnimalHomed(id)`
  OR `session.AnimalActive(id)` (existing dog companion suppression remains).
  Forest cow visible in sandbox when not owned/active; after farm homing a
  forest reload must spawn no wild/captured cow. Captured un-homed cow still
  restores captured at map spot for pre-home activation.
- `runtime.spawnFarmRoster(ts, iso, newlyHomed)` hub only:
  - Spawn one `FarmAnimalNPC` per `session.HomedAnimals()`, skipping IDs
    already present in `ActorManager`; use hub SpawnPoints `farm_dog` /
    `farm_cow`; missing marker fallback deterministic offsets near player
    spawn; malformed/unknown record logs and skips without breaking scene.
  - Register physics body + ActorManager; wire `SetOnFrame` to overlay update;
    wire `SetOnActivated` to shared activate path.
  - Cow homecoming: if `newlyHomed` contains non-dog animal (MVP `cow_0`),
    show dialogue once if manager present: `"The cow is home!"`,
    `"It will stay on the farm now."`; set banner `feedbackText =
    "Cow joined the farm!"`, `feedbackFrames = tutorialFeedbackFrames`.
    Repeat farm entry returns no newly homed -> no dialogue/banner/duplicate.
    Dog (`dog_0`) does not trigger generic homecoming; keeps 091 tutorial flow.
- Shared `runtime.activate(entry, ts, iso)`: remove entry/actor/body/overlay as
  today; look up record; if `UseMount` call mounted setter on `iso.Player()`;
  else if dog companion call `spawnCompanion`. Ensure one activation callback
  per actor; feedback for dog activation unchanged.
- `syncMountedPlayer(session, iso)` after init roster/map animals: active
  record with `UseMount` -> `SetMounted(true)`; otherwise false. Called on every
  scene start so forest/ark/hub selection state matches.
- `spawnCompanion`: unchanged dog follow, but only when session companion dog
  and no existing actor; farm entry has active cleared so no outside dog spawns
  with roster. Selecting dog at farm removes its `FarmAnimalNPC` and spawns one
  `DogCompanion`; selecting cow removes `FarmAnimalNPC` and mounts player.
- Farm selection uses existing `companionPrompt()` list and `[C]` key;
  captured usable `FarmAnimalNPC` yields `Ride mount`/`Activate companion`;
  non-usable none.
- Tutorial tasks: activation done uses `session.AnimalActivated(dog_0)` (not
  just current `Active`); return done uses `session.AnimalHomed(dog_0)`/
  hub location; approach done includes captured/activated/homed. Returning dog
  to hub completes list even after active clears; if dog was captured but never
  activated, activation task stays pending after homing and completes on farm
  activation.
- HUD: reuse existing companion prompt/banner/tutorial HUD; no new HUD type.
- Ark site: no delivery marker, no housing state, no changes to Ark progress.

### Map content [AC-6, AC-8]

`assets/tilemap/kenney-isometric-farm/kenney-isometric-farm.tmj`:
- Remove the `NPCS` `COW` object (`body_id cow_0`) to prevent ID collision with
  farm roster cow and unowned cow on fresh farm.
- Add SpawnPoints `farm_dog` near house/farm start and `farm_cow` at the old
  decorative cow area; bump `nextobjectid`.
- Forest map: add `locked_prompt` `Ride the cow home` to `HubExit`, and
  correct cow marker authored position from `(2432,896)` to `(1800,900)`
  world `(3600,900)` to match reset props/scene tests. Sandbox cow remains
  visible before dog phase.
- Existing tests expecting one hub `CowNPC` update to: fresh hub 0 owned farm
  animals; after homing cow/dog each roster actor spawned once.

## Test Plan (pre / act / post)

| AC | Pre | Act | Post |
|---|---|---|---|
| 1 | fresh session, forest cow captured | assert prompt; C edge, held C, dog active, non-usable, out-of-range | mount active, recorded Activated, dog record intact; no mutation on rejects |
| 2 | Noah unmounted vs mounted; fake input | SetMounted, move frames, Image, draw/overlay headless | mounted speed < on-foot, composite nonnil, no extra body/actor, normal depth body count |
| 3 | active cow in forest; route hub; route forest/ark | scene swaps and fresh scenes | mounted spawns with player outside; old actors cleared; hub entry clears active and mounts false; no wild marker duplicate |
| 4 | captured UseNone and usable cow | prompt/term checks + C | non-usable no prompt/action; usable activates; captured non-wild state |
| 5 | hub scene with mounted captured cow un-homed, mock dialogue | first OnStart then second/reload OnStart | first gives dialogue+banner+Homed cow; second no repeat; one cow actor; dog tutorial no generic homecoming |
| 6 | dog+cow homed; forest/ark/hub reloads; unmounted cow direct hub entry | scene swaps, map reload, re-entry, next forest load | farm roster spawns each once on hub; no forest/ark roster copy; unmounted cow reset/progress=0/no dialogue/banner/roster; next forest cow wild |
| 7 | homed dog and cow on farm, active cleared | C on dog/cow, held C, leave none | dog follows with one companion; cow mounts player slow; selecting replaces active; dog never deleted, no duplicate; active clears next hub entry |
| 8 | fresh hub/after homecoming | HUD/prompt/banner/dialogue/status sources + DrawOver headless | `[C] Ride mount`/`[C] Activate companion`, cow home dialogue/banner once, `At farm` labels, no panic/nil maps |
| 9 | existing suites + new tables | run targeted and `go test ./...` | `TestSession*`, `TestWildCow*`, player/farm tests, existing dog/cow/Ark/routing/platformer/beatemup pass with updated hub expectations |
| 10 | forest exit with no cow, unmounted captured cow, mounted cow; direct unmounted hub entry | Exit Locked/InteractionPrompt and E interact; mount and E route; hub HomeAtFarm then forest reload | exit open fresh, locked `Ride the cow home` while captured unmounted with no route/reset on E, unlocked `Return to Hub` while mounted; mounted route pending hub spawn; direct unmounted reset removes record/progress and no homecoming; next forest cow wild |

Edge tests: nil session methods; repeated `HomeAtFarm`; missing farm SpawnPoints
fallback; malformed/unknown record skip; active dog/cow route; dog-return tutorial
with active cleared; forest reload after homing; held C at scene start; no
materials/Ark progress mutation.
