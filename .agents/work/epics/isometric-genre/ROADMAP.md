# Isometric Genre — Roadmap

Cross-story sequencing. Story IDs do not imply execution order — read this file.

Update when a story moves to `active/` or `done/`.

---

## Sequence

Stories 078, 079, 080 are independent and can run in parallel.
Stories 081+ depend on them as shown below.

```
078-iso-coordinate-math  ──┐
079-iso-tilemap-rendering  ├──► 081-iso-character-archetype ──► 082-iso-phase-scene ──► 083-iso-game-wiring
080-iso-movement-skill   ──┘
```

---

## Status

| Story | Status |
|---|---|
| `078-iso-coordinate-math` | done |
| `079-iso-tilemap-rendering` | done |
| `080-iso-movement-skill` | done |
| `081-iso-character-archetype` | done |
| `082-iso-phase-scene` | done |
| `083-iso-game-wiring` | done |

---

## Parking Lot

- Elevation / multi-floor collision gating (extends `DepthLaneBody` pattern)
- Click-to-move input (uses existing `ClickToMoveSkill`)
- Isometric camera bounds clamping to map extents
- Per-entity iso Z-offset for raised objects (crates, walls)

---

## Recently Completed

- `078-iso-coordinate-math` — `internal/kit/isometric` projection math + depth key
- `079-iso-tilemap-rendering` — `Orientation` + `ParseBaseIso` iso tile draw path
- `080-iso-movement-skill` — `IsoMovementSkill` WASD remap
- `081-iso-character-archetype` — `IsoCharacter` + `IsoActorEntity`
- `082-iso-phase-scene` — `IsoPhaseScene` composing the beat-em-up scene with iso draw order/projection
- `083-iso-game-wiring` — demo phase + `iso-000.tmj` + cody-based iso player
- `084-iso-kenney-farm-map` — external image-collection TSX, tall sprites, layer offsets, Tiled-exact projection with `Scale`; demo now uses the Kenney farm sample map
