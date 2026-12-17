# SPEC — 093-hub-and-world-routing

## Locations & Phases

| Location | Phase ID | Map |
|---|---|---|
| `hub` | 3 | `assets/tilemap/kenney-isometric-farm/kenney-isometric-farm.tmj` |
| `forest` | 4 | `assets/tilemap/noah-forest/noah-forest.tmj` |
| `ark_site` | 5 | `assets/tilemap/noah-ark-site/noah-ark-site.tmj` |

`internal/game/world` owns location/phase mapping (game layer only).
All three phases use `GenreIsometric` + `SceneIsometricPhase`, `NoGoalType`,
and transition with `freshInstance=true`.

## Tiled Contracts (engine/render/tilemap)

```go
type ExitPoint struct {
    ID, TargetLocation, TargetSpawn, Prompt string
    X, Y int
}
type SpawnPoint struct { Name string; X, Y int }
type LandmarkPoint struct { ID, Type string; X, Y, Width, Height int }

func (t *Tilemap) GetExits() []ExitPoint
func (t *Tilemap) GetSpawnPoints() []SpawnPoint
func (t *Tilemap) GetSpawnPointPosition(name string) (x, y int, ok bool)
func (t *Tilemap) HasSpawnPoint(name string) bool
func (t *Tilemap) ResolveSpawnPosition(name string) (x, y int, ok bool)
func (t *Tilemap) GetLandmarks() []LandmarkPoint
```

- `Exits` object properties: `target_location`, `target_spawn`, `prompt`
  (ID from `body_id`, else Tiled object id/name).
- `SpawnPoints` marker name from `spawn_id` property, else object `name`.
- `Landmarks` object: `landmark_type`, else object `type`/`name`.
- Object coordinates convert with existing `objectToWorldPoint/Rect`
  (isometric X scaling). Object layers are read even if hidden.
- `ResolveSpawnPosition(name)`: named marker if present; else `PlayerStart`;
  else `ok=false`.

## Session (game/world)

```go
type Location string
const (
    LocationHub Location = "hub"
    LocationForest Location = "forest"
    LocationArkSite Location = "ark_site"
)
const PhaseHub, PhaseForest, PhaseArkSite = 3, 4, 5
func PhaseIDForLocation(Location) (int, bool)
func LocationForPhaseID(int) (Location, bool)

type CompanionKind string
const CompanionDog CompanionKind = "dog"
const DogCompanionID = "dog_0"
type CompanionSlot struct { Kind CompanionKind; AnimalID string }
func DefaultCompanionSlot() CompanionSlot // {Kind: CompanionDog}

type Session struct { Materials *gameitems.Materials; /* private fields */ }
func NewSession() *Session
func (s *Session) CurrentLocation() Location
func (s *Session) SetCurrentLocation(Location)
func (s *Session) PendingSpawn() string
func (s *Session) SetPendingSpawn(string)
func (s *Session) TakePendingSpawn() string // returns and clears
func (s *Session) Companion() CompanionSlot
func (s *Session) SetCompanion(CompanionSlot) // empty Kind -> default dog
```

- `NewSession`: empty Materials, location hub, pending spawn "", dog slot.
- Session survives scene creation/swaps. Engine/kit never import game.

## Routing (game/world)

```go
type ExitRoute struct { TargetLocation Location; TargetSpawn string }
type PhaseLookup interface {
    GetPhase(int) (phases.Phase, error)
    SetCurrentPhase(int) error
}
type SceneNavigator interface {
    NavigateTo(navigation.SceneType, navigation.Transition, bool)
}
func NewRouter(assets fs.FS, phases PhaseLookup, nav SceneNavigator, s *Session) *Router
func (r *Router) Travel(route ExitRoute) error
```

`Travel` validation (all before any mutation):
1. session/router deps present, target location maps to phase ID.
2. phase exists in PhaseLookup.
3. target phase tilemap loads from assets.
4. spawn resolves: requested marker if present, else `PlayerStart`; if
   neither reject.
5. Only on success: set phase, session current location, session pending spawn
   (requested marker or `""` for PlayerStart fallback); then
   `NavigateTo(phase.SceneType, transition.NewFader(0, FadeVisibleDuration), true)`.

Reject: return error, log error, no fade/navigate, no phase/session mutation.

## Exit entity (game/world)

`Exit` implements kit `Interactable` (`Collidable`, `CanInteract`, `Interact`)
and `InteractionPrompt() string`.

- `NewExit(spec tilemap.ExitPoint, cfg IsoConfig, onRoute func(ExitRoute) error) *Exit`
- Footprint centered on world marker, dimensions derived from `IsoConfig`;
  interact margin derived from `IsoConfig`; non-obstructive.
- `TargetLocation()`, `TargetSpawn()`, `InteractionPrompt()` expose parsed data.
- `Interact` only when in range; invokes callback, logs callback errors.

## TilemapScene / IsoPhaseScene integration

- `TilemapScene.SpawnPosition(name) (x,y int, ok bool)` delegates to tilemap.
- `TilemapScene.SetPlayerStartPositionAt(actor, name) bool`: position actor at
  resolved spawn (`y - actorHeight`), `false` if no spawn.
- `SetPlayerStartPosition(actor)` remains PlayerStart-only wrapper.
- `kit/isometric.Options.SpawnPointName func() string` (optional).
- `fullOnStart`: call resolver once; `hasPlayer` true when resolved; create/register
  player, add body, position at resolved spawn BEFORE `InitActors`; reset
  interaction edge state from current `CommandsReader().Interact` on start.
- Companion spawned in game `InitActors` after player position:
  - read `session.Companion()`; dog spawns using `NewDogNPC(ctx, cfg, nearX, nearY,
    DogCompanionID)` near player's world position; add to space + ActorManager.
  - dog follows player via existing ActorManager primary lookup.
  - hub map has no `DOG` NPC; cow remains. NPC factory no longer registers DOG.
- Game scene `NewIsometricPhaseSceneWithSession(ctx, session)` wires:
  - `materials := session.Materials` to HUD + item factory.
  - `SpawnPointName: session.TakePendingSpawn`.
  - sync `session.SetCurrentLocation` from current phase ID.
  - `Exits` -> `world.Exit` bodies with `router.Travel` callback.
  - `Landmarks` house -> non-obstructive placeholder drawable body.
  - `NewIsometricPhaseScene(ctx)` stays source-compatible with a fresh session.

## Map authoring

- Hub: keep existing map/layout/resources; remove DOG NPC (keep COW); add
  `SpawnPoints` (`hub_from_forest`, `hub_from_ark_site`), `Exits` to forest and
  ark_site, `Landmarks` house placeholder. PlayerStart stays (8048,2112).
- Forest / Ark Site: copies using existing tileset assets, own `.tmj`,
  PlayerStart + `from_hub` SpawnPoint + `Exits` returning to hub with matching
  hub return markers.

## Test Matrix (pre/act/post)

| AC | Pre | Act | Post |
|---|---|---|---|
| 1,2 | phase list loaded | GetPhases | IDs 3/4/5, isometric, map paths |
| 2,9 | maps on disk | LoadTilemap each | orientation iso, own path, spawn/exits/return |
| 3 | NewSession | mutate materials/location/spawn/companion | values persist; pending clears on Take |
| 4 | session wood/stone | item factory uses session Materials | harvest increments same counter across scene wiring |
| 5 | session default | scene OnStart | dog spawns near player; slot replaceable |
| 6 | hub map | parse NPCs | only cow; no DOG |
| 7 | Tiled fixture + maps | GetExits/GetSpawnPoints | world coords, target/spawn/prompt/names |
| 8 | valid exit in range | press E | E route via nearest, fader, fresh target scene, spawn marker/fallback |
| 8 edge | held E at scene start | OnStart + Update | no immediate retrigger until release |
| 8 edge | two exits in range | press E | deterministic nearest route |
| 8 edge | unknown location / missing spawn & no PlayerStart | Travel | error logged, no navigate/phase/session change |
| 8 edge | missing marker with PlayerStart | Travel | fallback spawn "", navigate |
| 8 edge | scene swap / re-enter | OnStart fresh scene | old bodies cleared, new player+dog at requested spawn |
| 9 | hub map | parse landmarks/exits | house placeholder + exits |
| 10 | hub scene | start/update | player, cow, single dog, resources, throw skill |
| 11 | full suite | tests | platformer/beatemup regressions pass |
