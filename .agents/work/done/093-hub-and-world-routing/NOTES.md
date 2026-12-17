# NOTES — 093-hub-and-world-routing

## Design Choices
- Engine/kit bridge is `AppContext.WorldState any`; game owns `world.Session`,
  preserving the three-layer architecture.
- Hub keeps existing phase `3` and map; new locations use stub maps phases `4`
  and `5`, loaded fresh on route so scene transitions clear old bodies/actors.
- Travel validation is side-effect free before phase/session mutation or fade;
  missing named spawn falls back to `PlayerStart`, and both missing rejects.
- Cross-scene interact latch (`MarkInteractionConsumed` →
  `InitialInteractHeld`) prevents held E from retriggering destination exits.
- Companion is session-spawned (not Tiled) so future tamed-animal replacement
  only changes the session slot; default is dog `dog_0`.
- Exit interact range derives from `IsoConfig` tile dimensions; all positions
  and ranges stay in world space.
- House landmark is data-only: no save/interior/time-travel behaviour.

## Risks / Gotchas
- `ActorManager.Clear` leaves `primaryActor` until the new scene registers its
  player; full scene start registers before `InitActors`, so companion spawn
  sees the fresh player.
- New stub maps reuse the farm tileset; map load/render is covered by tests.
- Keep the Tiled DOG removal in sync with scene map tests to avoid duplicate
  dog bodies.

## Future
- Replace active companion slot with tamed animals and their companion actors.
- Add interior/house interactions and real forest/Ark-site content.

## Playtest
**Standalone:** Yes — run `go run main.go`, start/continue to Isometric Farm
(phase 3). Verify house landmark, exits to Forest and Ark Site, `E` prompts,
fade to fresh location at spawn markers, dog beside Noah in every location, cow
in hub only, and wood/stone HUD persisting across locations.
