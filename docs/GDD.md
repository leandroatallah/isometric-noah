# Game Design Document — Isometric Noah

**Status:** Design source of truth. Implementation status is tracked in
[`.agents/work/epics/isometric-noah/`](../.agents/work/epics/isometric-noah/).

## 1. Overview and Technical Scope

- **Working title:** Isometric Noah (*Isometric Noé*)
- **Genre:** Real-time action-adventure / puzzle / exploration
- **Perspective and art style:** Pure 2D isometric view; minimalist pixel art
  with a mature atmosphere inspired by *Hyper Light Drifter*.
- **Production model:** Solo development with LLM assistance for sprite and
  animation specs, palettes, Tiled production instructions, and implementation.
- **Tech stack:** Go + Ebitengine, built on this repository's `engine` / `kit`
  framework. Physics, movement, jumping, scenes, sequences, audio, and input
  already exist.
- **Core technical task:** Adapt the existing engine to isometric projection
  and world-space collision.
- **Level design:** Hand-authored isometric tilemaps in Tiled (`.tmj`), loaded
  by the engine tilemap renderer.

## 2. Art Direction and AI Production Pipeline

- **Visual style:** Clean, minimalist pixel art. Subdued earth tones, stone
  grays, and moss greens. High-contrast accents are reserved for interactable
  elements.
- **LLM role:** Produce sprite specifications, color palettes, tileset layout
  instructions for Tiled, and render-sorting plans (Y-sorting).
- **Design constraints:** Clean silhouettes, low animation frame counts per
  sprite, and AI-assisted palettes to keep art production sustainable.

## 3. Controls and Framework Adaptation

- **Movement:** Real-time free movement in isometric world space. World
  coordinates are converted to screen coordinates only for rendering and
  pointer hit-testing.
- **Jumping:** Reuse the existing altitude/jump mechanics to clear height
  differences, low obstacles, and small gaps.
- **Core actions:**
  - Move / run
  - Jump
  - Interact / use tool (chop wood, mine stone, trigger mechanisms)
  - Companion ability / active skill

## 4. Gameplay Loop

```
Explore map and harvest wood / stone
              ↓
Expand / build Ark sections
              ↓
Unlock access to new map regions
              ↓
Solve puzzles and tame new animals
              ↓
Return the animal to the Ark
              └──────────────→ repeat
```

- **Building phase:** Noah collects environmental resources placed in Tiled
  maps and deposits them at the Ark site to construct new sections.
- **Exploration and taming phase:** Ark expansion opens paths to further
  regions and animal-capture puzzles.
- **Base return:** After taming an animal, Noah rides or guides it back to the
  Ark. The animal is housed there and Noah automatically reverts to his default
  companion, the dog.

## 5. Game Systems

### 5.1 Harvesting and Resources (Tiled Integration)

- **Fixed resource nodes:** Fallen trees and rocks are placed manually in Tiled
  and serve as both building resources and environmental obstacles.
- **Path unlocking:** Interacting with a resource node harvests the material and
  clears the path in the same action.
- **Collection cap:** Once Noah holds enough of a resource to cover the Ark's
  remaining requirement, nodes of that type stop granting material and their
  prompt explains that the resource is enough for the Ark.
- **Single requirement list:** The Ark uses one flat wood/stone requirement list
  (`6 wood, 3 stone` for the MVP) rather than hidden stages. Deposits are
  partial: Noah deposits whatever he carries toward the remainder and returns
  later with the rest.
- **Visual progress:** The Ark shows an incomplete construction sprite until the
  requirement is fully deposited. Completion triggers a black-screen transition
  and returns to the Ark site with the larger completed Ark sprite.

### 5.2 Companion and Mount System

- **Default dog (tutorial and base companion):**
  - The game begins by finding Noah's dog, which acts as the movement tutorial.
  - The dog starts without active utility skills.
  - After Noah delivers a tamed animal to the Ark, the dog automatically rejoins
    him when he steps outside.
- **Instant active companion:**
  - Solving an animal's puzzle tames it and immediately makes it the active
    companion or mount.
  - The animal is used on the trek back to the Ark for mobility or utility.
- **Streamlined roles:** Not every animal has a unique active skill. Many
  species share utility roles such as breaking barriers or increasing movement
  speed.

### 5.3 Taming Puzzles and Behavioural AI

- **Animal states:**
  - *Hostile / skittish* — blocks paths or attacks Noah if approached
    incorrectly.
  - *Docile* — relaxed posture; follows Noah or allows itself to be mounted.
- **Puzzle resolution:** Manipulate the environment (close gates, flip
  switches) or use the active companion to trap or calm the animal.
- **Failure state:** Being struck causes brief knockback/stagger. The animal
  resets to its initial puzzle-sector position. There is no punishing Game Over
  screen.

### 5.4 The Ark Hub

- Rescued animals reside peacefully on the Ark deck and interior.
- The Ark is continuous visual feedback of player progression.
- Depositing materials at the Ark site pays down its single requirement list;
  partial deliveries persist in the session across locations.
- Completing the requirement reveals the rebuilt Ark through a short
  construction transition rather than updating the site immediately.

## 6. MVP / First Level Architecture

1. **Initial spawn:** Noah starts, finds his dog, and activates default
   companion following.
2. **Resource gate:** Thickets and rocks yield wood and stone for the Ark's
   flat requirement list. Noah deposits partial loads at the Ark site until the
   requirement is met, with collection stopping once each resource is enough.
3. **First animal puzzle:** A sector contains a skittish animal. Noah uses
   environmental elements to tame it. The animal immediately becomes a mount to
   ride back.
4. **Completion:** The animal is placed inside the Ark, the dog rejoins Noah,
   and the Ark's visual state advances.

## 7. Technical Guidelines for Ebitengine (Go)

- **Isometric projection:** Implement world-to-screen coordinate conversion.
  The projection lives in `internal/kit/isometric`; physics stays in flat world
  XY space. See [ADR-010](adr/ADR-010-isometric-projection.md).
- **Render layering (Y-sorting):** Sort drawables by world `x + y` so Noah
  correctly passes behind or in front of trees and structures.
  `draworder.SortByIsoDepth` already provides this.
- **Map parsing (Tiled):** Load exported Tiled maps (`.tmj`) to populate
  isometric tile layers, object spawn points, and resource collision nodes.
- **Determinism:** All gameplay logic, projection math, and collision run on
  integer/fixed-point values. Rendering may use fractional screen positions.
