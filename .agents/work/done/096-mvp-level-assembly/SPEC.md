# 096-mvp-level-assembly — SPEC

## Packages & Files

- `internal/game/world/session.go`, `session_animals_test.go` — dog tutorial
  completion predicate.
- `internal/game/scenes/phases/isometric/animals.go` — gate the forest cow
  marker until the dog tutorial completes.
- `internal/game/scenes/phases/isometric/mvp_assembly_test.go` (new) — gate and
  assembled-flow integration tests.
- `internal/game/scenes/phases/isometric/cow_test.go`,
  `return_flow_test.go` — seed completed dog tutorial and update stale
  expectations.
- `internal/game/app/map_routing_test.go` — assembled map markers, bounds,
  obstacle overlap, and exit-target validation.
- `assets/tilemap/{kenney-isometric-farm/noah-forest,noah-ark-site}/*.tmj` —
  verify existing hub/forest/Ark-site maps only; no new map, phase, or animal
  sector. Fix existing marker/obstacle data only if a validation test proves an
  unreachable/overlapping required marker.
- `.agents/work/active/096-mvp-level-assembly/NOTES.md` — manual playtest script.

## Contracts and Signatures

### Session (`world/session.go`) [AC-4]

```go
// DogTutorialComplete reports whether the tutorial dog has been captured,
// activated, and homed at the farm.
func (s *Session) DogTutorialComplete() bool
```

- Nil-safe; false for missing record or when any of `Captured`, `Activated`,
  `Homed` is false.
- `true` only when `dog_0` exists with all three flags true.
- No new fields on `AnimalRecord`; derive from existing flags.

### Forest cow gate (`isometric/animals.go`) [AC-4, AC-8]

In `(*animalRuntime).initAnimals`, after `ParseMapAnimalMarker` succeeds and
before creating any actor/overlay/physics registration:

```go
if spec.Kind == "cow" && spec.Location == string(world.LocationForest) &&
    (r.session == nil || !r.session.DogTutorialComplete()) {
    continue
}
```

- Keep existing marker parsing, malformed-skip logging, homed/active skip, dog
  creation, actor registration, overlay tracking, and callbacks unchanged.
- When gated off, no `WildCowNPC`, cow body, ActorManager entry, overlay label,
  capture/call prompt, cow tutorial row, or cow status is observable.
- Once `DogTutorialComplete()` is true, the authored `cow_0` marker spawns
  normally at `(3600,900)` with reset `(3600,900)`, wild/calm, and persists
  captured/progress state through forest reloads.
- The forest dog marker is still suppressed by existing homed/active rules; no
  duplicate dog or cow.

### Assembled flow [AC-1..AC-8]

No new runtime systems or state. Existing routing, Ark, dog tutorial, cow
taming, mount return, farm roster, and HUD paths remain authoritative. Verify
the assembled sequence:

1. Fresh hub: no companion, no owned farm animals; forest exit locked.
2. Ark complete: forest exit unlocked and routes to forest `from_hub`.
3. Fresh forest: dog present; cow absent until dog tutorial complete.
4. Dog captured + activated + homed: farm roster contains dog; next forest load
   exposes one wild cow and no dog marker.
5. Cow captured + mounted: hub exit unlocks; mounted farm arrival clears active,
   homes cow, plays one-shot homecoming, spawns dog+cow roster once; Ark site
   remains construction-only (no delivery/housing).

### Map validation (`map_routing_test.go`) [AC-1, AC-6, AC-7]

```go
func TestAssembledMapsAuthorRequiredMarkersAndWalkablePositions(t *testing.T)
```

- Load hub/forest/Ark-site maps via existing `loadWorldMap`.
- Required marker matrix:
  - Hub: PlayerStart, SpawnPoints `hub_from_forest`, `hub_from_ark_site`,
    `farm_dog`, `farm_cow`; Exits to forest (`from_hub`,
    `requires_ark_complete=true`, locked prompt `Complete the Ark first`) and
    ark_site (`from_hub`); house landmark; harvestable TREE/ROCK items.
  - Forest: PlayerStart, SpawnPoint `from_hub`; Exit to hub (`hub_from_forest`,
    locked prompt `Ride the cow home`); Animals `dog_0` at `(6400,704)` and
    `cow_0` at `(3600,900)` with existing properties.
  - Ark site: PlayerStart, SpawnPoint `from_hub`; Exit to hub
    (`hub_from_ark_site`); `ark` landmark; no animal/delivery markers.
- Every map required marker must be inside world bounds:
  `0 <= x < Width*Tilewidth`, `0 <= y < Height*Tileheight`.
- No required PlayerStart, SpawnPoint, Exit, Animal, or Landmark anchor may lie
  inside a loaded `Obstacles` object rectangle. Use tilemap world conversion,
  not screen projection.
- Extend `TestAllMapExitsResolveOnTargetMaps` to cover all three maps and assert
  every exit target location/spawn resolves and required marker IDs are unique.

## Test Plan (pre / act / post)

| AC | Pre | Act | Post |
|---|---|---|---|
| 1 | load hub/forest/Ark maps | inspect required markers, exits, animal IDs, bounds, obstacle overlap | all required markers exist, unique, in bounds, unobstructed; exits resolve |
| 2 | fresh session + hub scene | inspect exits/animals, complete Ark via session deposit, fresh hub scene | initial forest locked; after Ark complete forest exit unlocked and routes to forest `from_hub` |
| 3 | fresh forest scene with completed-dog setup where needed | run dog capture `E`, activation `C`, return hub | dog captured/activated/homed once; farm roster has one dog; no duplicate dog |
| 4 | table of sessions: none; dog captured; activated not homed; homed not activated; complete | start forest scene; inspect cow bodies/prompts/labels/tasks; reload | cow absent until all three flags true; present once at `(3600,900)` after complete; captured/progress restored on reload |
| 5 | dog complete; forest cow scene | test locked exit, mount cow `C`, mounted exit route, hub `OnStart`, second hub entry | locked until mounted; hub arrival plays homecoming/banner once, roster dog+cow, active cleared, no wild cow/duplicate; no delivery state |
| 6 | completed scenes + dialogue mock | `DrawOver`/prompt/status/dialogue accessors; inspect marker rects | feedback sources non-empty, labels visible, markers in bounds/not obstacle-overlapped |
| 7 | full scripted route test | run hub→Ark→forest→dog→forest cow→hub sequence; assert transitions and route targets | end-to-end loop completes deterministically; all route targets resolve |
| 8 | existing suites after test updates | run targeted + `go test ./...` | existing hub/forest/Ark, dog/cow, mount, throw, harvest, routing, platformer, beat-em-up tests pass |
| 9 | map and phase registry | inspect phases/entities/states added | no new map/phase/delivery/save/new species code; only the cow gate + tests/docs change |

### Updated stale tests

- `cow_test.go`: seed `dog_0` captured+activated+homed before forest scene;
  expect zero wild dogs, initial dog tutorial rows empty; after cow approach
  expect 3 cow rows only; after cow capture expect task list empty.
- `return_flow_test.go`: seed completed dog tutorial in tests that expect the
  forest cow marker (including captured reset/mount flows) before asserting cow
  bodies; keep one-shot homecoming and roster tests unchanged.
- Keep existing malformed-marker fallback tests passing: gated cow skips safely,
  dog and exits still load.

### Pre / Act / Post triples

- `DogTutorialComplete`: pre missing/partial flags; act call; post only
  captured+activated+homed returns true; nil session false.
- Gate: pre session combinations; act forest `OnStart`; post cow counts,
  prompts, labels, tasks all absent/present as expected.
- Map markers: pre load maps; act inspect; post required markers valid/in
  bounds/not overlapping obstacle rects and exits resolve.

## Mock / Contract Inventory

- `internal/engine/mocks.MockDialogueManager` — existing; homecoming/dialogue
  assertions.
- `sessionFakeNavigator` — existing package-local test double; route calls.
- `input.CommandsReader` test stub — existing pattern; `E`/`C`/`F`/`G`.
- No new interfaces, mocks, or contract changes.
