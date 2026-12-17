# SPEC — 093-hub-and-world-routing

## Goal
Session-persistent hub/forest/Ark-site isometric routing built from Tiled
`Exits`, `SpawnPoints`, and `Landmarks` data.

## Interfaces / Contracts

### Engine bridge (`internal/engine/app`)
- `AppContext.WorldState any` — opaque game-layer session slot. Engine and kit
  never import game.

### Tiled parsing (`internal/engine/render/tilemap/tilemap_objects.go`)
- `Exit{ID, Name, X, Y, Width, Height, TargetLocation, TargetSpawn, PromptLabel}`
- `SpawnPoint{ID, Name, X, Y}`
- `Landmark{ID, Name, Type, X, Y, Width, Height}`
- `GetExits() []*Exit`
- `GetSpawnPoints() []*SpawnPoint`
- `FindSpawnPoint(name) (*SpawnPoint, bool)`
- `GetSpawnPoint(name) (x, y int, found bool)`
- `HasSpawnPoint(name) bool`
- `GetLandmarks() []*Landmark`
- Property aliases: target_location/target/location, target_spawn/spawn,
  prompt_label/prompt. Hidden object layers are still parsed. Positions convert
  to world space with `objectToWorldPoint`/`objectToWorldRect`.
- `GetPlayerStartPosition` rejects an empty PlayerStart layer.

### Game world session (`internal/game/world`)
- `Session`: shared `*gameitems.Materials`, current `Location`, pending spawn,
  `CompanionSlot`, cross-scene interact latch.
- `EnsureSession`, `AttachSession`, `SessionFromContext`.
- `BeginTravel`/`RequestTravel`/`JumpToLocation`; `ConsumePendingSpawn`.
- `ActiveCompanion` defaults to dog `dog_0`; `SetActiveCompanion` replaces slot.
- `MarkInteractionConsumed`/`ConsumeStartInteractionHeld`.
- `Router.Validate` is side-effect free; `Router.Travel` validates, logs
  rejection, updates phase/session only on success, latches interact, and calls
  `SceneManager.NavigateTo(targetSceneType, fader, true)`.
- `ExitInteractable` implements kit `Interactable` + `InteractionPrompt`;
  range derives from `IsoConfig` tile dimensions; disabled while transitioning.

### Kit scene (`internal/kit/scenes/phases/isometric`)
- `Options.ResolvePlayerSpawn func(*tilemap.Tilemap) (x, y int, found bool)`
- `Options.InitialInteractHeld bool`
- Full start resolves spawn before `InitActors`, registers/positions player,
  calls `InitActors`, then installs collision bodies.
- Interaction edge-detects the key; nearest eligible target chosen by squared
  distance, ties keep deterministic `Space.Bodies()` ID order.

### Game scene wiring (`internal/game/scenes/phases/isometric`)
- Uses session `Materials` for item factories and resources HUD.
- Spawns exits from tilemap into space; prompt HUD reads `InteractTarget`.
- Spawns active session companion near Noah via `spawnSessionCompanion`
  (`dog_0` for dog; unsupported future kinds log and skip).
- Phases: 3 = hub, 4 = forest, 5 = ark_site (`internal/game/app/phases_list.go`).

## Tiled Maps
- Hub `assets/tilemap/kenney-isometric-farm/kenney-isometric-farm.tmj`:
  remove Tiled DOG NPC, keep COW; add `Landmarks` house, `Exits` to
  forest/ark_site, `SpawnPoints` `hub_start`, `from_forest`, `from_ark`.
- `assets/tilemap/forest.tmj`, `assets/tilemap/ark_site.tmj`: isometric stub
  maps with `PlayerStart`, `from_hub` spawn, return exit to hub `from_forest` /
  `from_ark`.

## Tests
- `internal/game/world/{session,router,exit}_test.go`: session persistence,
  validation/rejection, routing, prompts/ranges, latch.
- `internal/engine/render/tilemap/tilemap_objects_test.go`: parsing/lookups.
- `internal/kit/scenes/phases/isometric/full_scene_test.go`: spawn resolver,
  fallback, held-E latch, deterministic nearest tie.
- `internal/game/scenes/phases/isometric/routing_wiring_test.go`: hub wiring,
  shared materials, companion placement, fresh scene swaps, re-entry spawns,
  scene cleanup, session persistence.
- `internal/game/scenes/phases/isometric/scene_test.go`: map layers/DOG
  retirement/house/exits/spawn points/stub maps.
- `internal/game/app/phases_list_test.go`: phase 3/4/5 mapping + sample phases.
- Existing tree/rock/dog/cow/player tests cover hub sandbox behaviour.
