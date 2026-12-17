# NOTES — 093-hub-and-world-routing

## Design Choices

- **Session lives in `internal/game/world`** and is injected into scene factory
  closures by game setup. `AppContext` stays engine-owned and knows nothing about
  game location types. Engine/kit only gain generic Tiled parsing (`Exits`,
  `SpawnPoints`, `Landmarks`) and an optional spawn-name resolver on the kit
  isometric scene options.
- **Routing validates before mutating.** `Router.Travel` loads the target map and
  verifies location, phase, and spawn before touching `PhaseManager`,
  `Session`, or `SceneManager`. Rejected routes therefore cannot fade, clear
  actors, or change phase.
- **Pending spawn is consumed on scene start.** `TakePendingSpawn` clears after
  the fresh scene resolves its marker, so later restarts do not reuse stale
  coordinates. An empty pending spawn means `PlayerStart`.
- **Spawn precedence:** named `SpawnPoints` marker on the target map, then
  `PlayerStart`; no fallback if neither exists.
- **Companion slot is data.** `CompanionSlot{Kind, AnimalID}` defaults to the
  dog; `AnimalID` is a hook for future tamed companions. Spawning is a kind
  dispatch in game wiring, not hardcoded in engine/kit.
- **Dog NPC retired from Tiled.** The hub map's DOG object is removed and the
  NPC factory no longer maps DOG; the session companion spawns the only dog.
- **Held-E guard on arrival.** `IsoPhaseScene.OnStart` seeds the interaction
  edge latch from the current input state, so a key held through a fade cannot
  fire an exit on the first frame of the new scene.
- **House landmark is a non-obstructive placeholder body.** It is authored as a
  Tiled `Landmarks` object and drawn as a simple colored silhouette; no save,
  time-travel, or interior behavior.

## Risks

- `SceneManager.NavigateTo(..., freshInstance=true)` creates a new scene before
  the fade callback swaps it; old scene remains interactive/rendered until fade
  midpoint, matching existing behavior. Router validation happens synchronously
  before the fade starts.
- Existing hub test asserting 2 NPCs must change to assert only the cow remains
  (intentional AC-6 behavior change).
- New maps copy the existing Kenney tileset assets because `io/fs` paths cannot
  traverse `..`; keep paths local to each map directory.
- Spawn markers are placed clear of exits/obstacles so arrival is walkable and
  releasing/repressing E at the spawn is intentional travel, not accidental.

## Future

- Tamed animal companion spawn kind + sprite/follow behavior.
- Ark construction systems reading persistent `Session.Materials`.
- House interior/save/time-travel interactions.

## Playtest

**Standalone:** Yes — run `go run main.go --skip-intro` (or choose Isometric
Farm from the menu). In the hub, walk near the house landmark and each of the two
exit markers: prompts `Go to Forest` / `Go to Ark Site` appear. Press E to fade
into the forest or Ark-site stub map; press E at the return exit to fade back to
the hub at the matching return spawn marker. Harvest a tree/rock in the hub,
travel, and confirm the HUD wood/stone counts persist. Confirm exactly one dog
follows Noah in every location and the cow remains in the hub.
