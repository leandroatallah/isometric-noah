# 105-debug-checkpoints

**Branch:** `105-debug-checkpoints`
**Bounded context:** Game Logic (`internal/game/`), with a small spawn option in Kit
**Lane:** medium

## As a...
Developer

## I want...
To press F7 and start from a named checkpoint, defined in a JSON file that a model can edit for me.

## So that...
I can test a new animal without walking to it or replaying earlier captures.

## Acceptance Criteria

Checkpoint file
1. Checkpoints live in `assets/data/checkpoints.json`. Adding or removing one needs no Go or Tiled change.
2. Each entry has an `id`, a `name`, a `map` (`farm`, `forest`, `ark_site`), a start position, and the animal state.
3. The start position is `near`: the `body_id` of an object already on that map (animal, barrier, landmark), plus an optional `offset`. Without `near`, Noah starts at `PlayerStart`.
4. Animal state is `at_farm` (animals already brought home) and `active` (the one animal following Noah or being ridden).

Loading
5. The F7 menu lists every checkpoint in file order, next to the existing Ark action.
6. Selecting one resets the whole session, applies the state through the existing capture and homing rules, and loads a fresh scene at the start position.
7. No dialogue, sound, or effect from the previous scene remains, and F7 still works after loading.
8. A scene that starts in the forest area of the farm map counts as the forest, so the active companion is not sent home. Normal farm arrival still homes animals.

First checkpoints
9. The file ships with these six:

| Name | Start | At farm | Active |
|---|---|---|---|
| Beginning | `PlayerStart` | - | - |
| Dog | near `dog_0` | - | - |
| After dog | near `dog_0` | - | `dog_0` |
| Cow | near `cow_0` | `dog_0` | - |
| Goat | near `goat_0` | `dog_0`, `cow_0` | - |
| After goat | near `barrier_forest_0` | `dog_0`, `cow_0` | `goat_0` |

Model workflow
10. A new `checkpoint` skill in `.agents/skills/` lets the developer ask in plain words, such as "create a checkpoint right after capturing the goat", or ask to remove one. The skill edits only the JSON file and runs the validation test.
11. A validation test checks every entry in the real file against the real maps and names the broken checkpoint and the reason.

## Edge Cases
- Validation rejects duplicate IDs, unknown fields, unknown maps or animals, and a `near` object missing from that map.
- Validation rejects a start position outside the floor or inside an obstacle.
- Validation rejects a checkpoint near a wild animal that would not appear, such as the cow before the dog is home.
- Validation rejects an `active` animal when the start is in the farm area, because arriving there sends it home.
- If the file is missing or invalid at runtime, the game logs the error and runs. F7 still shows the Ark action.
- Loading the same checkpoint twice gives the same result.

## Example

```json
{ "id": "goat", "name": "Goat", "map": "farm", "near": "goat_0", "offset": [-400, 0], "at_farm": ["dog_0", "cow_0"] }
```
