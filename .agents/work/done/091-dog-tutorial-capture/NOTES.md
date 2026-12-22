# NOTES — 091-dog-tutorial-capture

## Design Choices

- **Session companion starts empty.** `NewSession` no longer pre-fills the dog
  slot. `DefaultCompanionSlot()` stays available for `095` rejoin semantics, and
  activating `dog_0` writes `{Kind: CompanionDog}`. Other animals keep the 090
  `{Kind: CompanionAnimal, AnimalID}` slot contract.
- **Animals are map actors, not kit interactables.** `WildDogNPC` owns the
  animal model, `animals.Interaction`, and the shared `StatusOverlay` update.
  This keeps `E` capture and `C` activation on one edge-safe interaction object,
  while the existing kit `Interactable` path continues to serve exits, items,
  and the Ark site without double handling.
- **Marker schema is explicit and fail-safe.** Required properties are parsed
  in `ParseMapAnimalMarker`; invalid values return `false` so map reset/start
  logs and continues instead of fataling. Unknown behaviour follows the 090
  core parser and defaults to `Docile`.
- **Scene returns an embedded wrapper.** `Scene` embeds `*IsoPhaseScene` so
  existing callers use promoted kit methods, while game-package tests can
  inspect the runtime HUD sources deterministically.
- **Wander stays bounded.** The dog uses the cow's seeded timer/wander model but
  clamps its foot anchor inside `wander_radius-1` after movement and rests at
  the boundary. Authored marker `(6400,704)` with radius `96` sits inside the
  forest opening, so the dog cannot leave forest bounds.
- **Activation swaps actors in place.** On `C` activation the wild map dog is
  removed from space/ActorManager/status tracking and the session-spawned
  companion is created near Noah, preserving a single `dog_0` actor with no
  duplicate-ID race.

## Risks & Quirks

- `E` is both the kit interact key and the animal capture key. The tutorial dog
  sits at the forest end, not near the return exit, so both edge handlers do
  not overlap in authored content; if future content overlaps, capture and exit
  could both fire on one press.
- Held-state sync on scene start avoids immediate capture when arriving with
  `E` held; tests must stub `input.CommandsReader` and restore it.
- Witness status labels rely on `WildDogNPC.Update` calling the runtime frame
  callback once per map animal; currently one tutorial dog exists in forest.

## Future

- `094` can reuse the marker parser/runtime for puzzle animals and more actor
  kinds.
- `095` can restore `DefaultCompanionSlot()` after mount delivery and reuse the
  same companion spawn suppression/slot wiring.
- Optional HUD tutorial toast was left out; status label and prompt provide the
  required placeholder feedback. Save/load, final art/sfx out of scope.

## Playtest

- Unlock forest via Ark completion, travel from hub, follow path past the tree
  corridors to the far east opening; dog should be visibly alone, labeled
  `Docile` on approach with `[E] Capture animal`.
- Press `E`: label becomes `Captured (Docile)`, prompt changes to
  `[C] Activate companion`; walk away and back before activating to confirm it
  stays captured at the forest spot.
- Press `C`: dog disappears from map marker and a following companion appears
  beside Noah; leaving/re-entering forest, hub, and Ark site keeps exactly one
  companion dog near Noah.
