---
name: checkpoint
description: Create, change, or remove a debug checkpoint (F7 menu) from a plain-words request, such as "create a checkpoint right after capturing the goat".
---

# Debug Checkpoints

Edit only `assets/data/checkpoints.json`. Never change Go code or Tiled maps for a checkpoint. If the request needs that, stop and say why.

## Fields

| Field | Meaning |
|---|---|
| `id` | Unique `snake_case` name |
| `name` | Label in the F7 menu |
| `map` | `farm`, `deep_forest`, or `ark_site`. `farm` is the combined map the player normally uses; it has the first forest (dog, cow, goat, horse) and an Ark area. `deep_forest` has the wolf |
| `near` | `body_id` of an animal, barrier, or landmark on that map. Leave out to start at `PlayerStart` |
| `offset` | Optional `[x, y]` distance from `near`, in world pixels (a tile is 256×128). Negative x and y move toward the map's top corner |
| `at_farm` | Animals already brought home |
| `active` | The one animal following Noah or being ridden |

Leave out fields that are empty.

## Workflow

1. Read `assets/data/checkpoints.json` and copy the closest entry.
2. Find `body_id` values in the map file:
   `grep -o '"value":"[a-z_]*_[0-9]*"' assets/tilemap/kenney-isometric-farm/kenney-isometric-farm.tmj`
   (the other maps are in `assets/tilemap/noah-forest/` and `assets/tilemap/noah-ark-site/`).
3. Work out the state from the story order: dog, then cow, then goat.
   - "Before X" or "at X": earlier animals in `at_farm`, start near X.
   - "Right after capturing X": earlier animals in `at_farm`, X in `active`.
   - "X is home": X in `at_farm`.
4. Add the entry in play order, or remove the one asked for. Keep one entry per line.
5. Run the validation test:
   `go test ./internal/game/app -run TestCheckpointsFileIsValid`
6. If it fails, the message names the checkpoint and the reason. For an obstacle, floor, or tree patch error, change `offset` and run it again.

## Rules

- Start about 400 pixels from a skittish animal (`"offset": [-400, 0]`), so it does not flee at once.
- First forest animals other than the dog need `dog_0` in `at_farm`.
- `active` needs a start outside the farm area, because arriving there sends the animal home.

Report the checkpoint name and that it is in the F7 menu after restarting the game.
