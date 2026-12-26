# 8-direction sprites

An actor can show a different sprite sheet for each of the eight ways it moves
on screen. The engine picks the sheet from the movement, so the same actor data
works for the player (Noah) and for NPCs (the dog).

## Facing keys

| Key | Screen direction |
|-----|------------------|
| `e`  | right |
| `se` | bottom right |
| `s`  | bottom |
| `sw` | bottom left |
| `w`  | left |
| `nw` | top left |
| `n`  | top |
| `ne` | top right |

The isometric view projects world movement to the screen first. World +X moves
to the bottom right, so +X shows the `se` sprite.

## Mirroring

You only need to draw five facings. A facing with no sheet reuses its mirror
across the vertical axis, drawn flipped:

| Drawn | Also used for |
|-------|---------------|
| `e`   | `w` |
| `se`  | `sw` |
| `ne`  | `nw` |
| `s`   | `s` (no mirror needed) |
| `n`   | `n` (no mirror needed) |

If a facing has no sheet and no mirror sheet, the actor draws its normal
`path` sheet. A state with no `directions` block keeps the current behaviour:
one sheet, flipped by horizontal movement.

## Asset format

Add a `directions` map to the state. The keys are the facing names above.

```json
"walk": {
  "path": "assets/images/noah/noah-walk.png",
  "loop": true,
  "collision_rect": [ { "x": -48, "y": 0, "width": 128, "height": 64 } ],
  "directions": {
    "e":  { "path": "assets/images/noah/noah-walk-e.png" },
    "se": { "path": "assets/images/noah/noah-walk-se.png" },
    "s":  { "path": "assets/images/noah/noah-walk-s.png" },
    "ne": { "path": "assets/images/noah/noah-walk-ne.png" },
    "n":  { "path": "assets/images/noah/noah-walk-n.png" }
  }
}
```

Each sheet uses the same frame size as the state's `body_rect` (32 px for Noah
and all animal species) and the same frame count as the base sheet, so the
animation stays in step.

An unknown key stops the load with an error, so typos are caught at startup.

## Files to draw

Noah (32×32 cells; idle 4, walk 6, jump 3, fall 2, land 2, hurt 2,
die 4 frames):

- `assets/images/noah/noah-{idle,walk,jump,fall,land,hurt,die}-{e,se,ne,n}.png` — done

No `s` sheet is needed: the front view in `noah-idle.png` / `noah-walk.png` is
already the `s` facing, so `s` uses that sheet as its fallback.

Animals (dog, cow, horse, goat, wolf; 32×32 cells, 6 walk frames, 4 idle
frames; 4 direction sheets `e`, `se`, `ne`, `n`):

- `assets/images/{species}/{species}-{idle,walk}.png` — base front (`s`) view
- `assets/images/{species}/{species}-{idle,walk}-{e,se,ne,n}.png` — drawn facings

The animal base sheet is the front (`s`) view. `w`, `sw` and `nw` reuse the
mirror facing flipped. Animals have no `hurt` or `die` sheets.
