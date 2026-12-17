# 093-hub-and-world-routing

**Branch:** `093-hub-and-world-routing`
**Bounded Context:** Game Logic (`internal/game/`) + Scene / Tiled integration

## Story

As Noah, I want to start at my house hub and travel between the hub, forest,
and Ark site while my materials and companion persist, so each location is a
separate playable scene and Ark/taming systems share one session.

## Acceptance Criteria

- AC-1: The existing Kenney Isometric Farm phase (`3`) remains the boot hub and sandbox; its map is reused without re-authoring.
- AC-2: `forest` and `ark_site` are separate locations, each loaded as a fresh isometric phase scene from its own `.tmj` map (phases `4` and `5`).
- AC-3: A game-layer `world.Session` owns persistent materials, current location, pending spawn, and active companion slot; it survives scene swaps without engine or kit importing game.
- AC-4: Isometric scene wiring reads and writes the session's shared `Materials`, so wood/stone counts and HUD persist across locations.
- AC-5: The active companion slot defaults to the dog and is session-spawned near Noah in every location; the slot is structured for future replacement by a tamed animal.
- AC-6: The existing Tiled `DOG` NPC spawn is retired so the session-spawned companion is the only dog in the hub; other hub NPCs (cow) remain.
- AC-7: Tiled object layers `Exits` and `SpawnPoints` are parsed; exit objects expose target location, target spawn, and prompt label.
- AC-8: Pressing `E` in range of an exit shows its prompt and fades to a fresh target scene spawned at the named `SpawnPoints` marker, falling back to `PlayerStart`.
- AC-9: The hub includes a placeholder house landmark and exits to the forest and Ark site; the forest and Ark-site stub maps include a return exit to the hub.
- AC-10: Existing hub sandbox behaviour (harvesting, dog follow, cow, rock throw) remains playable and covered by deterministic tests.
- AC-11: Existing platformer and beat-em-up sample phases still pass regression tests.

## Behavioral Edge Cases

- Unknown target location: reject transition, log error, stay in current scene.
- Missing target spawn marker: fall back to target map `PlayerStart`; if neither exists, reject transition.
- `E` is edge-triggered: holding the key after arrival never retriggers an exit.
- Multiple exits in range: route to the nearest eligible exit deterministically.
- Scene swap clears old bodies and actors; session state, materials, and companion slot persist.
- Re-entering a location respawns Noah and companion at the requested spawn, not stale coordinates.
- Rejected or missing transitions must not fade, clear actors, or change phase.
- House landmark has no save, time-travel, or interior behaviour in this story.
- All routing and spawn positions stay in world space; tile dimensions come from `IsoConfig`.
