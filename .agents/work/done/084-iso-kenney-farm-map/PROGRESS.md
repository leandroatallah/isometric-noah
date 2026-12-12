# PROGRESS — 084-iso-kenney-farm-map

**Status:** ✅ Done

## Pipeline State
- [x] Story Architect
- [x] Spec Engineer
- [-] Mock Generator — no new interfaces; MapFS + in-memory PNG fixtures
- [x] TDD Specialist
- [x] Feature Implementer
- [x] Workflow Gatekeeper

## Log
- Recovered original `Sample.tsx` + Tiled sample from the CC0 Kenney pack to get
  the authoritative tile ids (12–22) and sprite anchoring.
- Moved map/tileset/sprites to `assets/tilemap/kenney-isometric-farm/`.
- Added `PlayerStart`, empty `Obstacles`/`Endpoint` layers; no map re-authoring.
- Engine: external TSX / image-collection support, layer offsets, scale-aware
  Tiled projection, cropped/scaled iso canvas, tall-sprite anchoring, iso depth
  sort.
- Kit: rewrote `WorldToScreen`/`ScreenToWorld` to Tiled math with `Scale`.
- Demo: phase 3 now boots the farm map at scale 0.25.
- Verified tile math independently against the original Kenney sample render.
- Fixed player immobility: `IsoMovementSkill` was missing `ActivationKey`, so it
  did not satisfy `skill.ActiveSkill` and `Character.Update` never dispatched
  `HandleInput`. Added the method, a compile-time interface assertion, and a
  movement integration test.
- Fixed `TilemapScene.GetTilemapWidth` using `Tileheight`; on 256×128 iso tiles
  the play area was too narrow and clamped the player to the right edge.
- Fixed diagonal drift and uneven speed: `IsoMovementSkill` now inverts the
  diamond projection so WASD moves along the matching screen axis, with diagonal
  key pairs resolving to the matching diamond tile edge. It sets velocity
  directly; the demo sets `MaxSpeed 0` to avoid the model's scalar world cap
  clipping screen-up vectors.
- Demo speed is 1.75 horizontal-axis screen px/frame (fractional override), and
  the camera uses the fractional `ScreenPositionF` projection with
  linear-filtered map/sprites so sub-pixel diagonal scrolling no longer shakes;
  the camera is snapped again in `Draw` after actors move.
- Fixed vertical movement feeling too fast against the isometric perspective:
  the skill had normalized *screen* speed, which made up/down cover twice the
  ground per frame as horizontal. It now normalizes in tile space and exposes
  `SetVerticalSpeedFactor` (1 = equal screen speed, `TileH/TileW` = physically
  constant ground speed). An initial full 2:1 correction made horizontal feel
  too quick, so the demo uses the intermediate `verticalSpeedFactor = 0.8` with
  a 1.45 px/frame horizontal pace (vertical ≈1.16).
- `go build ./...`, `go test ./...`, `golangci-lint run ./...`: clean.
