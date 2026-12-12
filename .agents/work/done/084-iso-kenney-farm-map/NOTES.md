# NOTES — 084-iso-kenney-farm-map

## Movement decision (playtest-driven)

The demo map is 2:1 isometric, so the vertical screen axis is foreshortened: one
screen pixel of vertical movement covers twice the ground distance of one
horizontal pixel. Three models were tried on the real map:

1. **Constant screen speed.** Simple, but up/down crossed tiles twice as fast as
   left/right, which read as "vertical too quick".
2. **Constant ground speed** (`verticalSpeedFactor = TileH/TileW = 0.5`).
   Physically correct — vertical is exactly half horizontal — but in playtest
   horizontal then looked too quick compared with vertical.
3. **Final: tile-space input + tunable `verticalSpeedFactor`.** Direction is
   projected exactly; only the speed metric is warped. `1` = equal screen
   speed, `TileH/TileW` = constant ground speed, values in between are a softer
   dip. The demo uses `0.8`.

Why tile space: WASD keys are the diagonals of the tile grid
(`Up = -col-row`, `Right = +col-row`, ...). Summing a key pair cancels one axis
and lands exactly on a tile line, so diagonal input stays parallel to the
diamond edges. The factor never changes direction, so this property holds for
any factor.

Demo numbers (`internal/game/scenes/phases/isometric/player.go`):

- `demoPlayerSpeed = 1.45` — horizontal screen px/frame
- `demoVerticalSpeedFactor = 0.8` — vertical ≈1.16 px/frame
- diagonal tile line ≈1.37 px/frame

Tuning knobs: `demoPlayerSpeed` and `demoVerticalSpeedFactor`.
`SetProjection` defaults the factor to `TileH/TileW`; call
`SetVerticalSpeedFactor` explicitly to change the feel.

## Camera and rendering

- The camera follows the player's foot anchor via the fractional
  `ScreenPositionF`, then snaps again in `Draw` after actors move. Using the
  rounded integer projection or a one-frame-stale center made the map shimmer.
- The map and sprites draw with `ebiten.FilterLinear`. At fractional speeds,
  nearest-neighbour sampling snapped sub-pixel scroll into uneven steps, which
  showed up as diagonal shake.
- Sprites are billboarded: their world `ImageOptions` are shifted so the
  bottom-center lands on the projected ground point. Tall sprites stay upright
  and sit on the tile correctly.

## Risks

- `IsoMovementSkill` sets velocity directly and ignores `SpeedMultiplier`;
  `MaxSpeed` must stay 0 or the movement model clips direction-dependent world
  vectors.
- `SetProjection` only sets the default vertical factor. If a caller tunes the
  factor before `SetProjection`, the explicit value is kept (tracked by
  `verticalFactorSet`), which is intentional but worth remembering.
- Isometric mouse picking is not wired; `ScreenToWorld` exists but the scene
  does not use it yet.

## Playtest

- WASD cardinal and diagonal input: diagonals follow the tile lines, no screen
  shake at fractional speeds.
- Vertical/horizontal feel signed off at `1.45` / `0.8`.
