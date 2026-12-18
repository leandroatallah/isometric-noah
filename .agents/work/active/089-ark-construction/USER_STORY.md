# 089-ark-construction

**Branch:** `089-ark-construction`
**Bounded Context:** Game Logic (`internal/game/ark`, `internal/game/world`, `internal/game/entity/items`) + Scene / Tiled integration

## Story

As Noah, I want to deposit harvested wood and stone at the Ark site so the Ark
advances through visible construction stages and completing it opens the
forest animal sector.

## Acceptance Criteria

- AC-1: `world.Session` owns persistent Ark progress (`*ark.Progress`) alongside shared materials, defaulting to the Ark stage list and surviving location/scene swaps.
- AC-2: `Materials` supports an atomic `Spend(wood, stone)` debit; insufficient or invalid amounts leave both counters unchanged.
- AC-3: `ark.Progress` tracks completed/total stages, exposes the next stage cost, and atomically deposits the next cost; completed progress rejects further deposits.
- AC-4: Tiled `Landmarks` expose string `Properties`; the Ark-site map authors one `ark` landmark consumed by game wiring.
- AC-5: The Ark-site phase (phase `5`) spawns a drawable, non-obstructive `ark.Site` interactable at the Tiled Ark landmark.
- AC-6: Pressing `E` in range of the Ark deposits the next stage cost atomically, advances the stage, and updates the Ark visual; insufficient materials leave stage and materials unchanged.
- AC-7: The Ark site placeholder visual changes with the completed stage; an Ark HUD shows completed/total stages and the next required materials (or Complete).
- AC-8: Tiled `Exits` support `requires_ark_complete` and `locked_prompt`; a locked exit shows the locked prompt and does not route when interacted.
- AC-9: The hub's forest exit requires Ark completion; once the Ark is complete, the exit routes to the forest (first animal-sector placeholder for `090`).
- AC-10: Ark progress, materials, location, and companion persist across hub, forest, and Ark-site reloads; existing hub harvesting, dog follow, cow, rock throw, and platformer/beat-em-up regressions pass.

## Behavioral Edge Cases

- Deposit with insufficient wood or stone: no debit, no stage change.
- Complete Ark: empty prompt, not interactable, deposit no-op.
- Missing Ark landmark on a map: no site spawned, scene still starts.
- Absent/unknown `requires_ark_complete` value: exit stays unlocked.
- Locked exit pressed in range: no route, log, fade, phase, or session mutation.
- Negative spend amounts rejected without mutation.
- Stage deposits are atomic full-cost only; no partial-deposit tracking.
- Complete stage persists across scene re-entry and unlocks the forest exit.
- Ark geometry derives from Tiled landmark and `IsoConfig`; placeholder art acceptable.
- Multiple exits in range still choose nearest eligible interactable deterministically.
