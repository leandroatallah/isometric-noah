# 096-mvp-level-assembly — NOTES

## Design Choices

- **Tutorial-complete predicate:** Cow visibility uses
  `Session.DogTutorialComplete()` (`Captured && Activated && Homed`), not
  `AnimalHomed` alone. Returning an unactivated dog homes it but leaves the
  tutorial mission pending, so the cow must stay hidden until the dog is
  activated too.
- **Runtime gate, no map fork:** The authored forest `cow_0` marker stays in the
  existing map; `initAnimals` skips it before actor/overlay/physics creation
  until the predicate is true. Existing forest map/phase is reused; no new
  animal sector.
- **Option A farm loop:** Farm remains animal home/roster; cow mount returns
  home with one-shot homecoming; Ark site has no delivery/housing. 096 only
  assembles and validates the loop; 095 behavior is not redesigned.
- **Tests seed a completed dog tutorial:** 094/095 cow tests previously assumed
  the cow was visible in a fresh forest. They now seed
  captured+activated+homed dog state and expect no dog tutorial rows/wild dog.
- **Ark-site exit alignment:** Map validation caught the authored Ark-site
  `exit_hub` anchor inside the right-side obstacle rect. The marker was moved
  one Tiled grid cell left into the authored wall opening (world rect
  `x=2560..2816`, center `(2688,896)`), keeping the return exit walkable and
  obstacle-free without changing the obstacle layout.

## Risks & Quirks

- Skip the gated cow at the top of the marker loop; skipping later could leak
  status overlay entries or tutorial rows.
- Existing tests asserting `len(tasks)==4` for fresh forest cow scenes will
  fail after gating; update them to zero dog rows before cow approach, then
  three cow rows.
- `E` still serves capture/interact/exit; keep gate tests away from dog/exit
  overlap.
- Map coordinates are world-space after Tiled conversion (`x` scaled for
  isometric). Use tilemap helpers in map validation, not screen projection.
- Cow reset/spawn remains `(3600,900)`; do not move existing dog/exit markers
  without updating exact-coordinate routing tests.
- Missing/malformed cow marker remains non-fatal; gated cow produces no log
  noise and does not block dog or exits.

## Future

- Save/load for Ark progress, captured animals, and farm state.
- Additional regions/species and shared animal utility roles.
- Ark-site plot events and finale animal entry (Ark site stays construction-only
  in MVP).
- Final placeholder-art and sound-design passes.

## Playtest

1. Fresh session in hub: no companion/farm animals; forest exit shows `Complete
   the Ark first` and stays locked.
2. Harvest and deposit partial loads until `6 wood, 3 stone`; finish Ark
   construction transition; forest exit opens.
3. Enter forest: dog waits at forest end; no cow actor, label, or prompt is
   visible anywhere.
4. Approach dog (dialogue + movement freeze), `E` capture, `C` activate; follow
   back to hub. Dog joins farm roster; tutorial rows clear; hub active
   selection clears.
5. Re-enter forest: dog marker is gone; cow appears at its existing forest area
   with status label. Verify calm/stressed/hostile, `F` calls, `G` shout,
   dash-proximity failure knockback/reset, then three calls and `E` capture.
6. Captured unmounted: forest→hub exit is locked with `Ride the cow home`.
   Mount with `C`; slow ride; exit unlocks; return home.
7. First farm arrival: cow homecoming dialogue/banner plays once, dog and cow
   wander farm (one each), active selection clears. Re-enter/reload: no repeat
   feedback or duplicates. Select one animal with `C` or leave with none.
   Ark site remains construction-only with no animal delivery/housing.
8. Record placeholder limitations explicitly in playtest notes.
