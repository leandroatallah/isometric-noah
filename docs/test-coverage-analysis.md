# Test Coverage Analysis: `internal/game/`

Date: 2026-12-21
Source: Static audit + measured Go coverage profile.

## Command

```bash
go test ./internal/game/... -coverprofile=/private/var/folders/f7/32bjjc41237byhnnh39xlpfw0000gn/T/opencode/game-cover.out
go tool cover -func=/private/var/folders/f7/32bjjc41237byhnnh39xlpfw0000gn/T/opencode/game-cover.out
```

## Summary

- **Total coverage: 58.6%** of statements.
- Project goal: 80% (`internal/game/`).
- **75 functions** at 0.0% coverage.
- Coverage run is not clean: 6 tests currently fail (1 in `app`, 5 in `scenes/phases/isometric`).

## Per-Package Coverage

| Package | Coverage | State |
|---|---:|---|
| `entity/actors/states` | 100.0% | ok |
| `scenes/phases` | 100.0% | ok |
| `world` | 85.9% | ok |
| `ui/hud` | 80.7% | ok |
| `entity/actors/npcs` | 80.7% | ok |
| `ui/speech` | 79.5% | ok |
| `entity/items` | 78.2% | ok |
| `render/vfx` | 70.0% | ok |
| `entity/actors/player` | 56.8% | ok |
| `scenes/phases/isometric` | 54.4% | **FAIL** |
| `entity/actors/enemies` | 46.8% | ok |
| `app` | 15.8% | **FAIL** |
| `entity/obstacles` | 0.0% | no test files |
| `scenes` | 0.0% | no test files |
| `entity/actors/events` | 0.0% | no test files |
| `scenes/phases/beatemup` | 0.0% | no tests to run |
| `scenes/phases/platformer` | 0.0% | no tests to run |
| `entity/types` | — | no test files (types only) |
| `scenes/types` | — | no test files (types only) |

## Current Test Failures

- `app`: `TestHubMapKeepsSandboxAndAddsRoutingData` — hub landmarks missing expected house landmark.
- `scenes/phases/isometric`:
  - `TestSessionHubSceneWiresCompanionExitsLandmarksAndMaterials` — house landmark body not spawned.
  - `TestDemoTilemapSpawnsNPCs` — cow spawn `(8440,1664)`, want `(8440,1920)`.
  - `TestDemoTilemapObstacleRectsAlignWithWalls` — no obstacle body covers wall cell `(8704,1920)-(8960,2048)`.
  - `TestDemoTilemapExternalTilesetResolved` — tilesets = 2, want 1.
  - `TestDemoTilemapRendersWithIsoProjection` — canvas `704x448`, want `448x292`.

## Findings (Ranked by Risk)

1. **Isometric scene/player wiring** (`scenes/phases/isometric/`)
   - 0% functions: `newLandmarkBody`, `Image`, `ImageOptions`, `UpdateImageOptions`.
   - Hub/tilemap tests currently failing; fix these first.
2. **`entity/items/fall_platform.go`**
   - `Update` 0%, `OnStart` 0%.
   - Add frame-counter-driven table tests for fall platform state timing.
3. **`entity/obstacles`**
   - Whole package 0%: `InitObstacleMap`.
   - Low-risk registration path, but currently untested.
4. **Cody / beatemup**
   - `entity/actors/player/cody.go`: `NewCodyPlayer`, `Update`, `GetCharacter`, `GetSpriteData`, `Hurt`, `OnTouch`, `OnBlock`, `SetInventory`, `Inventory`, `SetMelee`, `meleeStepAnimDuration` all 0%.
   - `scenes/phases/beatemup/player.go`: `newCodyPlayer` 0%.
   - `scenes/phases/beatemup/scene.go`: `NewBeatemupPhaseScene` 0%.
5. **`entity/actors/events`**
   - Package 0%: `Type` on `events_actor.go`.
   - Add table tests for event types and actor state transitions.
6. **App setup**
   - `app/setup.go`: `Setup` 0%.
   - `app/setup_audio.go`: `collectAudioInDir`, `collectAudioWithPrefix`, `collectSpeechBleeps` 0%.
   - `app/config.go`: `RegisterDebugFlags` 0%.
   - Add a `phases_list` consistency test: unique IDs, each genre maps to a scene type.
7. **Platformer**
   - `scenes/phases/platformer/scene.go`: `NewPlatformerPhaseScene` 0%.
   - `scenes/phases/platformer/player.go`: `newClimberPlayer`, `makeClimberDebugHook` 0%.
8. **Scenes root**
   - `scenes/init_scenes.go`: `InitSceneMap`, `InitSceneMapWithSession` 0%.
   - `scenes/scene_menu.go`: `refreshMenuLabels`, `OnStart` 0%.
9. **Shallow VFX coverage**
   - `render/vfx/vfx.go`: `SpawnAuraParticles` 0%; existing assertions look like non-nil checks.
   - Prefer lifetime expiry and frame-count position assertions.

### Corrections After Measurement

- Static audit suspected `entity/actors/npcs/iso_velocity.go` untested; measured `screenVelocityToWorld` = 100%.
- `entity/actors/states` measured 100%; no action needed.
- Static analysis (no shell access); treat candidate gaps as confirmed where measured above.

## Notes Against Project Rules

- `.agents/TESTING.md`: tests must be table-driven, deterministic, no `ebiten.RunGame`, no `time.Sleep`; physics/state tests must use a frame counter.
- `.agents/TESTING.md` priority #5 covers isometric wiring; entity/NPC/item gaps are outside the stated top priorities but count toward the 80% goal.
- No engine/kit contract changes needed for these gaps.

## Recommended Next Steps

1. Fix 6 failing tests in `app` and `scenes/phases/isometric`.
2. Add tests for `fall_platform` timing and `entity/obstacles`.
3. Add Cody/beatemup and `entity/actors/events` tests.
4. Add app `phases_list` consistency test and scene/root logic tests.
5. Re-run coverage to verify progress toward 80%.
