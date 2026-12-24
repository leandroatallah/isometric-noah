# 095-mount-return-flow

**Branch:** `095-mount-return-flow`
**Bounded Context:** Game Logic (`internal/game/entity/actors/animals`, `npcs`, `world`, `ark`, `scenes/phases/isometric`) + farm Tiled content

## Story

As Noah, I want to mount my captured cow, ride it slowly back to the farm, see
it join the wandering farm animals, and choose one owned animal or none before
each trip, so the taming loop closes and the farm grows.

## Acceptance Criteria

- AC-1: Approaching a captured usable mount (the cow) shows an activation
  prompt; pressing companion-action (`C`) activates it as the sole active
  travel mount. If another animal was active, it is replaced cleanly.
  Non-usable/capture-only and uncaptured animals expose no activation prompt.
- AC-2: While mounted, Noah and the cow move as one player-controlled unit in
  world space at a slow mount pace (slower than on foot), using normal input,
  collision, exits, and depth sorting. The mount and rider render as a single
  mounted presentation with no independent mount AI, duplicate actor, or extra
  collider. The cow is a one-purpose return mount, not a future traversal
  upgrade.
- AC-3: The active mount persists across location/scene swaps (for example
  forest → hub, or hub → forest/Ark site) and spawns with Noah in the next
  scene. Scene swaps clear old actors and never duplicate the mount or its wild
  map marker. On every farm arrival the active selection clears before the
  farm roster spawns, so no active mount persists into a farm scene load;
  selecting an owned animal at the farm afterward activates it for that trip.
  A captured-but-unmounted cow does not persist through farm entry: capture
  and saved taming progress reset, and the forest → farm exit stays gated until
  Noah rides the cow home.
- AC-4: Mount-capable and non-usable captured animals stay distinguishable:
  owned capture-only/non-usable animals wander the farm and expose no
  companion/mount activation prompt.
- AC-5: On the first farm arrival after riding the captured cow home, a
  one-shot homecoming dialogue and positive feedback play, `world.Session`
  records the cow as home/farm-owned, and the cow spawns wandering the farm
  using placeholder art. Re-entering or reloading the farm does not repeat that
  dialogue/feedback or duplicate the cow. Returning to the farm without riding
  the captured cow does not home it or show cow homecoming feedback; the cow
  capture and saved taming progress reset so the next forest visit starts with
  a wild cow. The tutorial dog keeps its existing tutorial completion feedback
  instead of generic homecoming.
- AC-6: All captured/owned animals live visibly on the farm (dog and cow
  wandering with placeholder art) and persist across farm, forest, and
  Ark-site scene reloads. Wild forest cow markers are suppressed once owned.
  Once the cow is ridden home, no world copy persists and returning to the
  farm shows exactly one cow there; an unmounted captured cow is reset instead
  of homed, so there is no stranded owned cow and no farm cow duplicate. The
  Ark site remains construction/plot-event only; no Ark animal delivery or
  housing is added.
- AC-7: At the farm, approaching an owned dog or cow and pressing `C` selects it
  as the sole active companion/mount for the next trip; leaving with no
  selection keeps no active companion. Dog uses existing follow steering; cow
  mounts. Selecting/mounting the cow keeps the dog in the farm roster and never
  deletes its progress; the dog stays visibly wandering the farm and is not
  spawned or following outside while the cow is active. No duplicate dog or cow
  appears.
- AC-8: Prompts, dialogue, and feedback clearly reflect activation, selection,
  and homecoming (for example `Ride mount`/`Activate companion` prompts and
  cow homecoming dialogue/banner); placeholder farm visuals clearly show owned
  animals. No final art, save/load, new species, Ark delivery, or Ark plot-event
  implementation is required.
- AC-9: Deterministic tests cover mount activation and one-slot replacement,
  slow mounted steering/collision/depth/presentation, persisted mounted routing
  and farm clearing, farm animal selection/follow, one-shot homecoming, farm
  roster reload persistence, forest marker suppression, gated forest exit and
  unmounted-return reset, mounted return, dog retention/no duplicates,
  non-usable animals, and existing dog/cow tutorials, Ark, platformer, and
  beat-em-up regressions.

## Behavioral Edge Cases

- Activation on uncaptured, already-active, non-usable, out-of-range, or
  unknown animals rejects without session mutation; activation input is
  edge-triggered so held keys do not repeat.
- Mounting the cow while the dog is active replaces the dog's outside
  companion/mount presence cleanly; the dog record, farm roster entry, and
  progress remain intact, and the dog is still wandering the farm on return.
- Mounted cow movement is slower than walking, collides normally with
  obstacles/exits, and sorts by one player/mount depth key. Scene swaps clear
  old actors and respawn the mounted state at the destination spawn.
- Entering the farm always clears active selection; both dog and cow wander
  once each. Re-entering locations never stacks companion/mount actors.
- Capturing the cow before completing the dog tutorial does not spawn or
  unlock the dog; the wild tutorial dog remains in the forest. Completing the
  dog tutorial later adds the dog to the farm roster without duplicating
  feedback or animals.
- Leaving the cow in the forest or at the Ark site does not create a stranded
  world animal when it was ridden home: the next farm load shows exactly one
  cow, and subsequent routes do not resurrect the forest wild marker.
- While the cow is captured but unmounted, the forest → farm exit is locked
  with a ride-home prompt; attempting it does not route or reset capture.
  Mounting the cow unlocks the exit. Any farm entry without the mounted cow
  (including direct session routing) resets the cow record and taming
  progress, does not home it, and plays no cow homecoming feedback.
- After an unmounted return reset, the next forest load restores one wild cow
  at its reset point with zero saved progress and no owned cow on the farm.
- Homecoming is one-shot per animal: repeated farm entries, reloads, and
  forest round trips do not replay the dialogue/banner or spawn duplicates.
- Missing or malformed farm/cow map data skips safely without breaking the
  farm, Ark site, or existing routes.
- No death or Game Over from mount/farm interactions; materials, Ark progress,
  and dog/cow tutorial mission states do not regress.

## Notes

- Sandbox currently shows the cow before the dog capture phase. Final-level cow
  visibility gating behind dog capture is deferred and tracked as a roadmap
  note, not part of this story.
- The Ark site's plot-event use (Noah speaking with God, neighbors taunting) is
  documented in the GDD but not implemented here.
