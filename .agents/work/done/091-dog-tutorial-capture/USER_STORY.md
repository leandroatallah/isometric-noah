# 091-dog-tutorial-capture

**Branch:** `091-dog-tutorial-capture`
**Bounded Context:** Game Logic (`internal/game/entity/actors/animals`, `npcs`, `world`, `scenes/phases/isometric`, `ui/hud`, `app`) + Tiled map content

## Story

As Noah, I want to find the dog alone at the end of the forest, capture it
without solving a puzzle, and activate it as my default companion, so the
capture/use flow is taught before later animals.

## Acceptance Criteria

- AC-1: `world.Session` starts with no captured animals and no active companion; boot-time dog companion spawning is removed until the dog is activated.
- AC-2: The forest map authors the dog at the forest end from Tiled `Animals` with docile behaviour, automatic taming rule, companion use, and a limited wander radius; hub cow stays unchanged.
- AC-3: The dog is always docile and wanders only within its authored radius around its forest spawn; it never attacks or triggers failure/reset.
- AC-4: Approaching the dog shows its world-anchored `Docile` behaviour/status label and a capture prompt; pressing `E` captures it through the automatic rule with no puzzle and records it in session; proximity alone never captures it.
- AC-5: After capture, approaching the dog shows a companion-action activation prompt; pressing the companion-action input activates dog use, sets it as the active default companion, and starts existing follow steering.
- AC-6: Re-entering the forest before activation restores the captured dog at its map spot with no duplicate companion; after activation the wild map marker is suppressed and every location session-spawns the single companion dog near Noah.
- AC-7: The forest exit stays locked with its visible locked prompt while Ark construction is pending; completing the Ark enables normal travel to the forest tutorial.
- AC-8: Status/prompt feedback updates on approach, capture, activation, and state change; held keys cannot recapture/reactivate; activation on a wild or non-usable animal is a no-op.
- AC-9: Tutorial feedback is visible with placeholder styling (status label, prompt, optional short HUD message); no final art, sound pass, or save/load.
- AC-10: Deterministic tests cover map dog spawn, approach/status label, `E` capture, activation/follow, pre/post-activation re-entry, no duplicate dog, locked forest prompt, and existing harvest/Ark/throw/cow/platformer/beatemup regressions.

## Behavioral Edge Cases

- Pressing `E` out of range or on a wild/uncaptured dog does nothing; pressing companion-action on a wild dog does nothing.
- Held `E` or companion-action does not repeat capture/activation; key edges are frame-safe.
- Captured-but-unactivated dog persists in session across scene swaps at its mapped spot.
- Active dog suppresses the forest wild marker so exactly one dog exists in every location.
- Forest re-entry before capture respawns a fresh docile wild dog at its map spot.
- Dog wander remains inside its radius/reset home and does not leave the forest bounds.
- Missing dog marker or malformed animal properties skips safely without breaking forest start.
- Delivery/housing and later animal puzzles are out of scope; dog rejoin after delivery belongs to `095`.
