# 095-mount-return-flow

**Branch:** `095-mount-return-flow`
**Bounded Context:** Game Logic (`internal/game/entity/actors/animals`, `companions`, `world`, `ark`, `scenes/phases/isometric`) + Tiled map content

## Story

As Noah, I want to activate my captured mount, ride it back to the Ark, deliver
it into the Ark, and have the dog rejoin me, so the taming loop closes and
progression is visible.

## Acceptance Criteria

- AC-1: Approaching a captured usable mount shows an activation prompt; pressing the companion-action input activates mount use and replaces the active companion with the mount.
- AC-2: While mounted, Noah moves with the mount in world space, uses normal input/collision, sorts correctly by depth, and is not controlled or rendered as a separate duplicate actor.
- AC-3: The active mount persists across location/scene swaps and spawns with Noah in the next scene for the return trek; captured mount state cannot be lost by routing.
- AC-4: Mount-capable and non-usable captured animals remain distinguishable: non-usable animals expose no mount/companion activation prompt.
- AC-5: Near the Ark site's delivery interaction, Noah can deliver the captured mount once by prompt + `E`; delivery transitions the animal to housed, removes its active mount/companion use, and updates `world.Session`.
- AC-6: Delivered animals are persisted as housed and shown visibly at the Ark using placeholder art; housing persists across Ark-site/hub/forest reloads and cannot be delivered twice.
- AC-7: After delivery, the dog is restored as the default active companion on the next outside scene entry, session-spawned near Noah, follows with existing steering, and does not duplicate any wild/delivered animal.
- AC-8: The Ark visual/housing placeholder and prompt/status feedback clearly reflect delivery; no final art, save/load, or additional species required.
- AC-9: Deterministic tests cover mount activation/input/steering, persisted mounted routing, delivery prompt/one-shot, housed persistence, dog rejoin/spawn, no duplicates, and existing characters/Ark/platformer/beatemup regressions.

## Behavioral Edge Cases

- Activation on uncaptured, already active, non-usable, out-of-range, or unknown animal rejects without session mutation.
- Mount activation when dog is active replaces dog cleanly; dog does not remain spawned/following simultaneously.
- Mounted collision with obstacles/exits follows existing world-space physics and routing; scene swap clears old actors and respawns mount in new scene.
- Delivery without captured mount, out of range, or already delivered is a no-op; failed delivery preserves mount/session.
- Dog rejoin after delivery occurs once; re-entering locations keeps exactly one dog.
- Repeated activation/delivery key presses are edge-triggered; held keys do not double-trigger.
- Delivered animal placeholder remains stable if Ark-site scene reloads; missing delivery marker skips safely without breaking Ark site.
- No death/Game Over from mount/delivery interactions; no materials/Ark progress regression.
