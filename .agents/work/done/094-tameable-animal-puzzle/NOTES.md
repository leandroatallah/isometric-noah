# NOTES — 094-tameable-animal-puzzle

## Design Choices

- **Mood is separate from behaviour profile.** `Behaviour` (docile/skittish/hostile) stays the authored profile; `Mood` (docile/stressed/hostile) is runtime state. The wild status label now shows mood so the cow can teach stress and calm; the dog's default docile mood keeps its labels unchanged.
- **Cow is stationary at its reset point.** The hub `CowNPC` stays a decorative wanderer. `WildCowNPC` reuses the cow character setup helper but does not wander, so ranges, knockback, and reset are deterministic.
- **Call range equals awareness radius.** The cow is stressed only inside awareness, so the same radius defines when a call is valid. After a call the cow stays docile while Noah is still inside (`calmHold`); it becomes stressed again only after Noah leaves and re-enters.
- **Failure uses existing rule events.** Dash/shout/spook emit `TriggerFailure`; `StepRule` clears progress, session progress clears, cow resets and goes hostile. Knockback moves Noah in world space in fixed 2-pixel steps for 12 frames and roots him with `SetImmobile`; no damage, death, or Game Over.
- **Progress persistence uses session methods, not rule internals.** The cow saves `animal.Progress().Progress` after each call step and restores it through `StepRule.Restore`. Capture clears it. A captured cow spawns captured with a completed rule so it never restarts the wild loop.
- **`Name` on `Animal` only adds prompt nouns.** Dog leaves it empty to keep `"Capture animal"`; cow sets `"cow"` so prompts read `"Capture cow"`.
- **Tutorial is dialogue plus HUD rows.** Cow rows appear only after Noah first enters the cow's awareness radius, so the existing dog tutorial counts and tests stay valid when the player is at the dog.

## Risks & Quirks

- `E` stays shared with capture, interact, and weapon next; `F` and `G` are new edge-detected keys and must be synced on scene start like `E`/`C` so held keys do not repeat.
- Status label text now includes `· Calm p/r` for incomplete step rules; the automatic dog rule is complete so its labels do not change.
- Cow uses `use=mount`; existing generic `C` activation may still mark the cow as active through `world.Session`. Mount control, delivery, housing, and dog rejoin stay in `095`.
- Knockback moves the player body directly and clamps to map dimensions when the space provides them; collision with obstacles is not resolved during those 12 frames.
- `WildCowNPC` decides dashing from the player's actor state (`kitstates.StateDashing`), not raw input, so Shift tap only fails when the dash state is active inside awareness.
- The forest `Animals` layer now has two markers; `map_routing_test.go` and forest scene tests that assumed one dog must count by type.

## Future

- `095`: mount activation, delivery to the Ark, housing, and dog rejoin.
- Later animals can reuse the same mood, call/shout edges, and step rule with different ranges, steps, or the shout action.

## Playtest

- Teleport near the forest cow, walk in slowly, press `F` while stressed, back out, repeat three times, then press `E`.
- Check failure with `G`, with Shift-dash inside awareness, and by walking into the cow; confirm reset point, knockback, and retry.
- Swap scenes and return; confirm partial progress and captured state persist.
