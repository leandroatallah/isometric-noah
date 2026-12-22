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
  regions and animal-capture/taming mechanics.
- **Base return:** After capturing and activating an animal, Noah rides or
  guides it back to the Ark. The animal is housed there and Noah automatically
  reverts to his default companion, the dog.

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

- **Capture required; use optional:** Every animal must be captured before it
  can be used or housed. Not every animal can serve as a companion or mount;
  some are capture-only.
- **Activating animal use:** After capture, Noah approaches the animal and
  presses the companion-action input to activate its use. A dog follows as a
  companion; a horse can be mounted. Non-usable animals show no activation
  prompt.
- **Default dog (tutorial and base companion):**
  - The dog waits fixed at the end of the forest as the tutorial animal. It
    does not wander.
  - It is always docile and uses the automatic taming rule. When Noah enters
    its wider approach area, a tutorial dialogue opens and movement freezes.
    Its status label appears as soon as the dog is visible on screen. Noah
    presses `E` near it to capture it without solving a puzzle.
  - Capture shows feedback and a follow-up dialogue that teaches companion
    activation. Noah must approach the dog and press the companion-action input
    to activate its use. The dog then follows as the default companion and has
    no active utility skill.
  - A tutorial mission list tracks the dog flow: approach, capture, activate,
    and return home to the farm. Returning to the farm hub transfers active
    animals to the farm area and completes the list.
  - After Noah delivers a tamed animal to the Ark, the dog automatically rejoins
    him when he steps outside.
- **Activation before use:** Completing an animal's taming rule makes it
  captured, but companion/mount use starts only after the companion-action
  input activates it.
- **Streamlined roles:** Not every animal has a unique active skill. Many
  species share utility roles such as breaking barriers or increasing movement
  speed, while some have no companion or mount use at all.

### 5.3 Animal Behaviour, Taming Rules, and Puzzles

- **Behaviour states:** Animal behaviour profiles include docile, skittish, and
  hostile. Behaviour controls wild AI and is separate from capture progress.
  A docile animal may still need capture before it can be used.
- **Behaviour status feedback:** A world-anchored label above an animal shows
  its current behaviour/status while the animal is visible on screen. It also
  updates when the status changes. Placeholder text/styling is acceptable.
- **Taming rules as event-driven interfaces:** Capture/taming mechanics are
  interchangeable. Mechanics such as automatic/no-puzzle capture, moving an
  animal into a specific area, offering the correct food, or solving an
  environmental puzzle emit trigger events. The configured taming rule
  evaluates those events and reports progress, completion, or reset. New rule
  types plug in without changing animal, capture, companion, or UI core logic.
- **Explicit capture:** Even an automatic taming rule requires an explicit
  capture interaction when the animal is capturable (`E` with a prompt).
  Touching a docile animal on foot does not capture it.
- **Puzzle resolution:** Puzzle-backed rules track partial progress, complete
  once, and reset on failure/reset events. Completion emits the capture/taming
  event. Mechanics may manipulate the environment (close gates, flip switches)
  or use the active companion to trap or calm the animal.
- **Failure state:** Being struck causes brief knockback/stagger. The animal
  resets to its initial puzzle-sector position. There is no punishing Game Over
  screen and no death loop.

### 5.4 The Ark Hub

- Rescued animals reside peacefully on the Ark deck and interior.
- The Ark is continuous visual feedback of player progression.
- Depositing materials at the Ark site pays down its single requirement list;
  partial deliveries persist in the session across locations.
- Completing the requirement reveals the rebuilt Ark through a short
  construction transition rather than updating the site immediately.
- **Navigation gate:** While the Ark construction requirement is pending, forest
  navigation is disabled. The forest exit remains visible with a locked prompt
  so the player understands why the path is unavailable.

## 6. MVP / First Level Architecture

1. **Hub start and Ark resource gate:** Noah starts in the house hub without a
   companion. While the Ark construction requirement is pending, forest
   navigation stays locked and the forest exit shows a locked prompt. Noah
   harvests thickets and rocks for wood and stone and deposits partial loads at
   the Ark site until the flat requirement (`6 wood, 3 stone`) is met, with
   collection stopping once each resource is enough.
2. **Forest access and dog tutorial:** Completing the Ark unlocks the forest.
   At the end of the forest, the docile dog waits fixed in place. Its status
   label appears as soon as it is visible on screen. Entering its wider
   approach area opens a tutorial dialogue and freezes movement until dialogue
   closes. Press `E` near it to capture it with the automatic taming rule;
   capture shows positive feedback and a new dialogue teaches pressing the
   companion-action input near the dog to activate it as the default
   companion, which follows Noah. A corner mission list tracks approach,
   capture, activation, and return home; returning to the farm hub transfers
   active animals to the farm area and completes the list.
3. **First tameable animal puzzle:** A later sector contains a skittish animal.
   Noah uses the configured capture/taming rule (environmental gate/switch,
   area, food, or other mechanic) to capture it. Failure is knockback and sector
   reset, not death. After capture and activation, the animal is available for
   use, such as a mount for the return trek.
4. **Completion:** The animal is placed inside the Ark, the dog rejoins Noah
   when he steps outside, and the Ark's visual state advances.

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
