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
  framework. Physics, movement, scenes, sequences, audio, and input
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
- **Core actions:**
  - Move / run
  - Interact / use tool (chop wood, mine stone, trigger mechanisms)
  - Call animal (`F`) / shout (`G`) for taming rules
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
Return the animal to the farm
              └──────────────→ repeat
```

- **Building phase:** Noah collects environmental resources placed in Tiled
  maps and deposits them at the Ark site to construct new sections.
- **Exploration and taming phase:** Ark expansion opens paths to further
  regions and animal-capture/taming mechanics.
- **Base return:** After capturing and activating an animal, Noah rides or
  guides it back to the farm. It joins the wandering farm roster, Noah's active
  selection clears, and he chooses one owned animal or none before the next
  trip.

## 5. Game Systems

### 5.1 Harvesting and Resources (Tiled Integration)

- **Fixed resource nodes:** Fallen trees and rocks are placed manually in Tiled
  and serve as both building resources and environmental obstacles.
- **Path unlocking:** Interacting with a resource node harvests the material and
  clears the path in the same action.
- **Collection cap:** Once Noah holds enough of a resource to cover the Ark's
  remaining requirement, nodes of that type stop granting material. Rocks stay
  blocked with a prompt that explains why. Trees stay choppable so Noah can
  clear them out of the way, but chopping them grants no wood.
- **Single requirement list:** The Ark uses one flat wood/stone requirement list
  (`6 wood, 3 stone` for the MVP) rather than hidden stages. Deposits are
  partial: Noah deposits whatever he carries toward the remainder and returns
  later with the rest.
- **Visual progress:** The Ark shows an incomplete construction sprite until the
  requirement is fully deposited. Completion triggers a black-screen transition
  and returns to the Ark site with the larger completed Ark sprite.

### 5.2 Companion and Mount System

- **Capture required; use optional:** Every animal must be captured before it
  can be used. Not every animal can serve as a companion or mount; some are
  capture-only.
- **Farm animal roster:** Captured animals belong to the farm hub and wander
  there visibly. Outside the farm, only the currently selected animal travels
  with Noah. Animal placement outside the farm is not persisted: if Noah leaves
  a dog or other owned animal in the forest or at the Ark site, it is present
  at the farm when he returns. The captured cow is the exception: it must be
  ridden home; entering the farm without riding an unmounted captured cow
  resets its capture and saved taming progress instead of homing it.
- **Arriving at the farm:** Entering the farm clears the active companion/mount
  selection and restores the full owned roster wandering at the farm. Only
  walking into the farm area counts as arriving: Noah keeps his companion or
  mount when he returns from the deep forest to the first forest. A newly
  captured animal delivered home (the mounted cow or the homed dog) triggers a
  one-shot homecoming dialogue and positive feedback on its first farm arrival
  (the tutorial dog keeps its existing tutorial completion feedback). The cow
  does not home or play cow homecoming feedback when Noah returns without
  riding it.
- **Choosing an active animal:** Before leaving the farm for the forest or the
  Ark site, Noah approaches one owned animal and presses the companion-action
  input to select it, or leaves with no companion. There is one active
  companion/mount slot per trip; selecting the cow replaces the dog.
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
    and return home to the farm. Returning to the farm hub clears the active
    selection, places the dog in the farm roster, and completes the list.
  - If Noah rides the cow, the dog stays at the farm as part of the owned
    roster; it is not spawned or following during that trip, but is never
    lost and wanders the farm again on return.
- **Activation before use:** Completing an animal's taming rule makes it
  captured, but companion/mount use starts only after the companion-action
  input activates it.
- **Streamlined roles:** Not every animal has a unique active skill. Many
  species share utility roles such as breaking barriers or increasing movement
  speed, while some have no companion or mount use at all.
- **Goat (barrier breaker):** The goat is a companion that clears bramble
  barriers. Noah presses `E` near the brambles while the goat is his active
  companion. No other animal can clear them.
- **Horse mount:** The horse is faster than Noah on foot. Brambles stay
  cleared, so Noah can leave the goat at the farm and ride the horse on later
  deep forest trips.
- **Wolf (capture-only):** The wolf has no companion or mount use. After
  capture it wanders calmly at the farm with the other animals.
- **Tutorial cow mount:** The cow is slow while ridden and exists as a
  one-purpose return mount: Noah rides it home to the farm after capture. It is
  not intended as a useful traversal upgrade in later phases. Noah can
  walk between areas while the cow is captured but unmounted; returning to
  the farm on foot resets the cow
  capture and taming progress, with no homecoming feedback and a fresh wild cow
  on the next forest visit.
- **Cow visibility gate:** The forest cow is hidden until the dog tutorial is
  complete (dog captured, activated, and homed at the farm); it then appears in
  the existing forest encounter area on the next forest visit. Before that gate,
  no cow actor, status label, prompt, or tutorial row is visible.

### 5.3 Animal Behaviour, Mood, Taming Rules, and Puzzles

- **Behaviour profiles:** Animal behaviour profiles include docile, skittish, and
  hostile. The profile is the species' general temperament and is separate from
  capture progress. A docile animal may still need capture before it can be
  used.
- **Mood:** Mood is an animal's current reaction state while wild. A skittish
  animal can move from docile to stressed to hostile as Noah moves and acts.
  Mood controls wild reactions and is shown in the status label. Mood is not
  stored across scenes; capture progress is. The wild cow shows `Calm` for its
  default docile state, `Stressed`, `Hostile`, `Tame` once its taming rule is
  complete, and `Captured` once captured, so `Tame` clearly means capture is
  ready.
- **Cow movement by state:** A calm wild cow wanders slowly near its reset
  point and never moves toward Noah. A stressed cow stays still. A hostile cow
  runs away from Noah. A tame or captured cow stays still.
- **Behaviour status feedback:** A world-anchored label above an animal shows
  its current mood/status while the animal is visible on screen. It also
  updates when the mood or status changes. Placeholder text/styling is
  acceptable.
- **Call and shout actions:** Noah has two separate vocal actions: call (`F`)
  and shout (`G`). Some animals respond to a call; others respond to a shout.
  Both are edge-triggered, so holding the key does not repeat the action. They
  work inside an animal's interaction radius, so Noah does not need to touch
  the animal. A wrong action can spook an animal.
- **Call rule (cow and horse):** Both follow the same rule. The wild cow is docile while Noah is far. When Noah
  walks into its awareness radius, the cow becomes stressed. Pressing call
  while the cow is stressed and inside the interaction radius calms it back to
  docile and counts one step (`call_1`, `call_2`, `call_3`). Noah is briefly
  rooted for one second while the cow walks away. It does not come back: it
  stays in its new spot, so Noah must follow it, approach, and call again. The
  cow goes a bit far; the horse goes twice as far, so it is harder to tame. The
  goat walks away like the cow. Trees and the forest edge turn them aside, and
  they never leave the forest on their own. After three calm calls the cow is tame. Calling while the cow is
  docile or out of range does nothing. Shouting at the cow startles it and
  counts as a failure. Status labels and tutorial text show mood and prompts,
  not the number of calls needed.
- **Too-fast approach and failure:** Dashing toward the cow inside its
  awareness radius, stepping into its spook radius, or shouting at it inside
  the interaction radius makes the cow hostile. Noah gets brief
  knockback/stagger, the cow resets to its sector reset point, and partial
  call progress resets. Noah must move out of the cow's awareness radius; the
  cow then returns to docile and he can try again. Once all three calls are
  complete the cow is tame: it stays docile, and dashing, getting close, or
  shouting no longer makes it hostile, so Noah can walk into the interaction
  radius and press `E` to capture it. There is no punishing Game Over screen
  and no death loop.
- **Offer-food rule (wolf):** The wolf is hostile when Noah is close and can
  knock him back. Call (`F`) calms it for a short time. Noah then throws food
  (`X`) inside its vision radius, and the wolf walks over to eat. After three
  meals it is tame, and Noah presses `E` near it to capture it. If the wolf
  cannot reach the food, that meal does not count.
- **Taming rules as event-driven interfaces:** Capture/taming mechanics are
  interchangeable. Rules such as calling, shouting, moving an animal into a
  specific area, offering the correct food, or solving an environmental puzzle
  emit trigger events. The configured taming rule evaluates those events and
  reports progress, completion, or reset. New rule types plug in without
  changing animal, capture, companion, or UI core logic.
- **Explicit capture:** Even an automatic taming rule requires an explicit
  capture interaction when the animal is capturable (`E` with a prompt). For
  the cow, capture needs touching the cow (body overlap); the wider interaction
  radius is only for call and shout. Taming rule completion does not capture
  the animal by itself.
- **Puzzle resolution:** Puzzle-backed rules track partial progress, complete
  once, and reset on failure/reset events. Completion emits the capture/taming
  event. Mechanics may manipulate the environment (close gates, flip switches)
  or use the active companion to trap or calm the animal.

### 5.4 The Ark Hub

- Rescued animals live and wander on the farm hub for the MVP; the Ark site is
  used for construction, plot events, and later story beats rather than animal
  housing. A future finale can show rescued animals entering the Ark.
- The Ark is continuous visual feedback of player progression.
- Depositing materials at the Ark site pays down its single requirement list;
  partial deliveries persist in the session across locations.
- Completing the requirement reveals the rebuilt Ark through a short
  construction transition rather than updating the site immediately.
- **Navigation gate:** While the Ark construction requirement is pending, forest
  navigation is disabled. The forest exit remains visible with a locked prompt
  so the player understands why the path is unavailable.
- **Plot events:** The Ark site also stages scripted story events, such as Noah
  speaking with God or neighbors coming to taunt him, alongside construction
  and animal progression.

### 5.5 Forest Regions and Bramble Barriers

- **First forest:** The forest area of the farm map holds the starting animals:
  dog, cow, goat, and horse. Noah walks there from the farm.
- **Deep forest:** A separate map for harder animals. It starts with the wolf;
  more dangerous animals can join later. Each wild animal lives in one region
  only.
- **Bramble barrier:** Thorny brambles block the deep forest entrance, on the
  east side of the first forest. Noah cannot walk around them or cut them
  himself. The goat clears them. The dog tutorial and the goat are required
  to pass; the cow and horse are optional.
- **No dead ends:** Every first-forest animal stays reachable while the
  brambles stand, so the player always has a way to get the goat.
- **Lasting change:** Cleared brambles never grow back during the session.
- **Travel:** Noah enters with `E` at the entrance and returns to the same spot,
  with his companion or mount.
- **Food:** Noah can pick up food in the deep forest. Later ideas are side
  pockets with food behind more brambles, and food from trees.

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
   companion, which follows Noah. A small top-right mission list tracks
   approach, capture, activation, and return home; returning to the farm hub
   clears the active selection, places the dog in the farm roster, and
   completes the list.
3. **Forest cow tutorial (behaviour and mood):** After the dog tutorial is
   complete, the existing forest encounter area holds a wild cow as the first
   tameable animal. It is calm while Noah is far (wandering near
   its reset point) and becomes stressed when he approaches calmly (staying
   still). Noah presses call (`F`) inside its interaction radius to calm it.
   Noah is rooted briefly while the cow walks away and stays in a new spot,
   then he follows it and calls again. Dashing in, stepping too close, or pressing
   shout (`G`) makes the cow hostile: Noah is knocked back, the cow resets to
   its reset point and runs away from Noah, and the call progress clears. Noah
   moves out of range and tries again. After three calm calls the cow shows
   `Tame`; Noah touches it and presses `E` to capture it. After capture, the
   cow is a slow, one-purpose mount used only to bring it home to the farm; it
   is not a useful traversal upgrade for later phases. Entering
   the farm without riding it resets the cow capture/progress to wild with no homecoming.
4. **Completion:** Noah rides the captured cow slowly home to the farm. On
   first mounted arrival with the cow, a homecoming dialogue and positive
   feedback play, the cow joins the wandering farm roster, and the active
   selection clears so Noah chooses one animal or none before the next trip.
   The dog remains part of the farm roster. The completed Ark stays as the
   construction and plot-event site.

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
