# 106-wolf-obstacles-and-farm-roster

## As a...
Player

## I want...
The wolf to respect trees and rocks while wild, and to live at the farm after I capture it.

## So that...
The wolf behaves like the other animals before the deep forest opens, and its difficult capture has a visible reward.

## Acceptance Criteria
- [x] The wild wolf does not walk through trees, tree patches, rocks, barriers, or map obstacles, while chasing Noah or walking to food. It uses the same animal movement check as the other animals.
- [x] If the wolf cannot reach the food, it gives up after a frame limit, counts no step, and becomes hostile again. It never stays stuck.
- [x] A captured wolf joins the farm roster when Noah enters the farm, and wanders there calmly. It does not attack.
- [x] The farm wolf shows no companion or mount prompt, and `C` near it does nothing.
- [x] The "skip unknown farm animal" log no longer appears for the wolf.
- [x] The homecoming dialogue and banner name the animal that came home. Today every animal except the dog shows the cow text.
- [x] Add table-driven tests for blocked chase, blocked food walk with the frame limit, farm spawn, no activation, and homecoming text. Use frame counters.
- [x] Remove the two fixed wolf bugs from `TODO.md`.

## Notes
Lane: medium. Build this story first; see the epic `ROADMAP.md`.

- Movement: `stepBy` in `internal/game/entity/actors/npcs/wild_wolf.go` sets the position directly. The shared check is `moveAnimalPosition` in `animal_obstacles.go`.
- Farm roster: `farmKindForRecord` and `onFarmHomecoming` in `internal/game/scenes/phases/isometric/animals.go`.

Playtest: press F2 and jump to the forest phase after the dog tutorial. Lead the wolf behind a tree, then capture it and return to the farm.
