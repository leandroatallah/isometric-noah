# 095-mount-return-flow — NOTES

## Design Choices
- Farm hub is the animal home and wandering roster; Ark site stays construction
  and future plot-event ground. No Ark delivery/housing marker is added.
- Option A: one active companion/mount slot per trip. Selecting cow replaces
  dog outside; dog stays owned, visible, and selectable on the farm. Arriving
  farm clears selection before roster spawns; selecting an animal at the farm
  activates it immediately for that trip.
- Cow is a slow one-purpose return mount (`MountScreenSpeed=0.9` vs Noah 1.45);
  not a future traversal upgrade. Mounted state is a `NoahPlayer` composite
  visual plus normal player physics/depth, with no separate mount actor or
  collider.
- Farm roster stores only `Homed`/`Activated`/`Captured` flags plus existing
  `Active`; MVP derives species by stable IDs (`dog_0` dog, `cow_0` cow).
  Unknown IDs skip safely; add explicit species metadata when more animals land.
- Hub decorative COW NPC removed because it collided with owned cow `cow_0`
  and would show an unowned cow on a fresh farm. Roster cow reuses the same
  visual style as a captured `FarmAnimalNPC`.
- Homecoming generic dialogue/banner is cow-only; tutorial dog keeps 091
  tutorial completion flow. `Activated` is persisted separately from `Active`
  so clearing active at farm does not reopen the tutorial mission list.
- Sandbox leaves forest cow visible before dog phase; final gating goes to 096.
- Captured cow return is mount-gated: forest → hub exit locks with
  `Ride the cow home` while the cow is captured but unmounted. `HomeAtFarm`
  independently resets an un-homed unmounted cow capture/progress (and clears
  active if selected) instead of homing it, so direct routing cannot bypass the
  rule or trigger cow homecoming. Mounted cow return homes once and keeps the
  one-shot dialogue/banner.

## Risks & Quirks
- `AnimalRecord.Location` now becomes `hub` on first farm entry; activation at
  farm relies on homed record location matching current location.
- Existing tests expecting active dog after hub return or hub decorative cow
  must be updated to new farm-clearing/roster semantics.
- Composite draw must keep sprite anchor at player foot; watch mirrored/facing
  directions and cow's 4-direction sprite set.
- `WildCowNPC` currently only handles interaction while wild; captured branch
  must edge-detect `C` so cow activation works in forest before homing.
- `HomeAtFarm` before runtime init is essential; otherwise cleared active dog
  still spawns as companion alongside farm roster.
- Reset fallback deletes the cow record and saved progress; `ResetAnimalCapture`
  is ID-scoped and clears active/companion if that animal was selected.
- Forest cow marker authored coordinate corrected to match reset props; exact
  map test guards it.
- Gated exit is only forest → hub when the session requires mounted cow return;
  hub forest exit remains Ark-gated, and already-homed cows do not lock it.
- Missing `farm_dog`/`farm_cow` SpawnPoints use deterministic offsets; never log.Fatal.

## Future
- Gate cow marker behind dog capture phase in 096/final level assembly.
- Add explicit species/kind metadata to `AnimalRecord` for varied farm animals.
- Ark-site plot events (Noah speaks with God, neighbors taunt) and eventual
  animal-entry finale remain future stories/parking lot.

## Playtest
- Fresh farm: no owned animals or decorative cow duplicate.
- Capture dog, activate, return farm: tutorial completes, dog wanders farm.
- Capture cow, mount in forest (slow), ride to hub: one-shot dialogue/banner,
  cow wanders farm, no companion active.
- Try forest hub exit while cow captured but unmounted: locked prompt, no
  travel/reset; mount unlocks. Directly enter hub unmounted: capture/progress
  reset, no dialogue/banner/farm cow, next forest visit wild.
- Select dog, leave/re-enter; select cow, ride to forest/ark, return farm:
  selection clears and both animals remain exactly once on farm.
- Mounted cow route hub repeatedly: no stranded forest cow, no duplicate;
  unmounted hub entry repeatedly: no homed cow, no duplicate, fresh wild cow
  on next forest visit.
