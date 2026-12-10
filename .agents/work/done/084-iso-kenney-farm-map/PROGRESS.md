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
- `go build ./...`, `go test ./...`, `golangci-lint run ./...`: clean.
