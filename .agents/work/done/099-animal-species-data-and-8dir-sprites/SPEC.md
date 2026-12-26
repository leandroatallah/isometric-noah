# SPEC — 099-animal-species-data-and-8dir-sprites

## Goal

Add the data layer and final art for the 5-species animal roster: dog, cow,
horse, goat, wolf. No gameplay wiring beyond the typed loader. Maps do not get
new animal spawn markers.

## Data file (`assets/entities/animals/species.json`)

Top-level `{"species": [...]}` with exactly one entry per species:

```json
{
  "species": [
    {
      "id": "goat",
      "name": "goat",
      "entity": "assets/entities/npcs/goat.json",
      "use": "companion",
      "role": "barrier_breaker",
      "taming_rule": "call_shout_mood",
      "variant": "goat",
      "behaviour": "skittish",
      "mount_speed": 0,
      "food_steps": 0,
      "vision_radius": 0,
      "calm_hold_frames": 0,
      "rule": {
        "interact_radius": 200,
        "awareness_radius": 320,
        "spook_radius": 80,
        "call_steps": 3,
        "failure_reaction": "charge_knockback",
        "call_move": "retreat_return"
      }
    }
  ]
}
```

Species table:

| id | name | entity | use | role | taming_rule | variant | behaviour | mount_speed | food_steps | vision_radius | calm_hold_frames |
|---|---|---|---|---|---|---|---|---|---|---|---|
| `dog` | dog | `assets/entities/npcs/dog.json` | companion | none | automatic | `` | docile | 0 | 0 | 0 | 0 |
| `cow` | cow | `assets/entities/npcs/cow.json` | mount | none | call_shout_mood | cow | skittish | 0.9 | 0 | 0 | 0 |
| `horse` | horse | `assets/entities/npcs/horse.json` | mount | none | call_shout_mood | horse | skittish | 2.0 | 0 | 0 | 0 |
| `goat` | goat | `assets/entities/npcs/goat.json` | companion | barrier_breaker | call_shout_mood | goat | skittish | 0 | 0 | 0 | 0 |
| `wolf` | wolf | `assets/entities/npcs/wolf.json` | none | none | offer_food | `` | hostile | 0 | 3 | 160 | 180 |

Rule values (match current behavior for dog/cow):

| id | interact_radius | awareness_radius | spook_radius | call_steps | failure_reaction | call_move |
|---|---|---|---|---|---|---|
| `dog` | 96 | 0 | 0 | 0 | `` | `` |
| `cow` | 200 | 320 | 80 | 3 | knockback | retreat_return |
| `horse` | 200 | 320 | 80 | 3 | knockback | avoid |
| `goat` | 160 | 320 | 80 | 3 | charge_knockback | retreat_return |
| `wolf` | 96 | 0 | 0 | 0 | knockback | none |

`cow.acceptance`: 320/200/80 and 3 call steps match the current forest cow
marker. `cow.mount_speed` 0.9 matches `gameplayer.MountScreenSpeed`.

## Typed loader (`internal/game/entity/actors/animals/species.go`)

- `const SpeciesDataPath = "assets/entities/animals/species.json"`
- Types and constants:
  - `SpeciesID string` with `SpeciesDog`, `SpeciesCow`, `SpeciesHorse`,
    `SpeciesGoat`, `SpeciesWolf`.
  - `Role string` with `RoleNone = "none"`, `RoleBarrierBreaker = "barrier_breaker"`; `Valid()`.
  - `TamingRuleKind string` with `TamingRuleAutomatic = "automatic"`,
    `TamingRuleCallShoutMood = "call_shout_mood"`, `TamingRuleOfferFood = "offer_food"`; `Valid()`.
  - `FailureReaction string` with `FailureKnockback = "knockback"`,
    `FailureChargeKnockback = "charge_knockback"`; `Valid()`.
  - `CallMove string` with `CallMoveRetreatReturn = "retreat_return"`,
    `CallMoveAvoid = "avoid"`, `CallMoveNone = "none"`; `Valid()`.
  - `SpeciesRule{InteractRadius, AwarenessRadius, SpookRadius, CallSteps int; FailureReaction FailureReaction; CallMove CallMove}`
  - `Species{ID SpeciesID; Name, Entity string; Use UseKind; Role Role; TamingRule TamingRuleKind; Variant string; Behaviour Behaviour; MountSpeed float64; FoodSteps, VisionRadius, CalmHoldFrames int; Rule SpeciesRule}`
  - `SpeciesData{Species []Species}`
- `LoadSpeciesData(fsys fs.FS, path string) (SpeciesData, error)`:
  - Reads, unmarshals, and validates. Every error includes `species data` and
    the species ID when known.
  - Rejects missing/empty: `id`, `name`, `entity`, `use`, `taming_rule`,
    `behaviour`.
  - Rejects unknown or invalid: `id`, `use`, `role` (empty normalizes to none),
    `taming_rule`, `behaviour`, `variant` (call_shout_mood requires a non-empty
    variant), `failure_reaction`, `call_move`, negative numbers.
  - Rejects duplicate IDs.
  - `use == mount` requires `mount_speed > 0`; non-mount requires `mount_speed == 0`.
  - `role == barrier_breaker` requires `use == companion`.
  - `taming_rule == call_shout_mood` requires: positive `call_steps`,
    `interact_radius`, `awareness_radius`, `spook_radius`;
    `spook_radius < interact_radius <= awareness_radius`; valid
    `failure_reaction` and `call_move`.
  - `taming_rule == offer_food` requires `use == none`, positive `food_steps`,
    `vision_radius`, `calm_hold_frames`, `interact_radius`, and valid
    `failure_reaction`.
  - Implements `fs.FS` only; no globals.
- `func (d SpeciesData) ByID(id SpeciesID) (Species, bool)`
- `func (s Species) HasRole(role Role) bool` (nil-safe value receiver; normalizes empty to none).

## Art (`assets/images/{dog,cow,horse,goat,wolf}/`)

- 32x32 frame cells for all 5 species.
- Directions map keys `e`, `se`, `ne`, `n` on `idle` and `walk`.
- Base `path` sheet is the front (`s`) view. `w`, `sw`, `nw` reuse the mirror
  sheet; `s` falls back to the base path.
- Frame counts: `idle` 4, `walk` 6.
- Dog and cow: update entity JSON and images; remove `hurt` and `die` states
  and image files; change dog frame cell from 24 to 32.
- Horse, goat, wolf: add `assets/entities/npcs/{horse,goat,wolf}.json` and
  sprites. Use the same body_rect/collision_rect pattern as cow (32x32 body,
  footprint collision rect `{-48, 0, 128, 64}`).
- No `hurt`/`die` for any species.
- Add a generator at `scripts/gen/animals/main.go` (`go run ./scripts/gen/animals`)
  that writes all sheets deterministically. The script is the art source; the
  generated PNGs are committed.

## Acceptance Criteria Map

- AC-1 species.json has 5 entries, all fields, species table above.
- AC-2 all entries define id, name, entity, use, role, taming_rule, variant,
  behaviour, mount_speed, wolf values, rule values.
- AC-3 goat only `barrier_breaker`; wolf `none`; horse/cow `mount`; dog/goat
  `companion`.
- AC-4 dog/cow values match current behavior (cow radii/call steps/mount speed).
- AC-5 typed loader + table-driven tests (valid, missing, invalid, clear errors).
- AC-6 all 5 species have 32x32, 4 directions (e, se, ne, n), 4 idle / 6 walk.
- AC-7 dog/cow JSON and images updated; hurt/die removed; horse/goat/wolf added.
- AC-8 existing dog tutorial and cow tests stay green (update only frame-size
  expectations where the spec changes 24 -> 32).
- AC-9 no map files or animal spawn markers changed.

## Tests

- `animals/species_test.go`: asset data valid + table assertions, loader
  malformed table with error substring checks, `ByID`, `HasRole`, enum `Valid`.
- `animals/species_assets_test.go`: every species has an entity JSON that
  parses, only `idle`/`walk` states, 32x32 body, 4 directions
  `e`/`se`/`ne`/`n`, correct frame counts, all PNG files exist and match their
  cell/frame dimensions; no hurt/die files for dog/cow.
- Update `npcs/iso_init_npcs_test.go` dog frame 32x32.
- Update `npcs/cow_test.go` to assert directions `e`,`se`,`ne`,`n` and no
  hurt/die.
- Update `scenes/phases/isometric/player_footprint_test.go` dog width 32.
