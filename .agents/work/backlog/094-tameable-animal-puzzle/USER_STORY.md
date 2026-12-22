# 094-tameable-animal-puzzle

**Branch:** `094-tameable-animal-puzzle`
**Bounded Context:** Game Logic (`internal/game/entity/actors/animals`, `puzzles`, `world`, `scenes/phases/isometric`, `app`) + Tiled map content

## Story

As Noah, I want to capture a skittish animal using its configured non-automatic
taming rule and retry after failed approaches, so I can tame my first usable
animal without combat or Game Over.

## Acceptance Criteria

- AC-1: A Tiled-authored first tameable-animal sector is reachable after the dog tutorial and uses existing location/routing rules; hub, forest, and Ark-site flows stay intact.
- AC-2: One concrete non-automatic taming rule is implemented end-to-end through the `090` rule interface (using Tiled rule markers and trigger events); it is not the automatic rule and captures only when the rule completes plus explicit capture interaction.
- AC-3: The animal spawns from Tiled with skittish behaviour, an authored reset point, and the configured taming rule; existing cow placeholder and charged rock throw may be reused.
- AC-4: Approaching the skittish animal shows its behaviour/status label above it and updates when its status changes; prompt/status feedback is readable with placeholder styling.
- AC-5: Wrong approach or being struck triggers brief Noah knockback/stagger and resets the animal to its Tiled reset point; partial rule/puzzle progress resets; no death, Game Over, material loss, or broken session.
- AC-6: Completing the rule emits its completion once, performs capture (`Wild → Captured`), persists the captured animal in `world.Session`, and leaves the animal calm/docile in the sector.
- AC-7: Captured state and rule completion survive scene swaps and forest/sector re-entry; a captured animal cannot be recaptured or reset back to wild.
- AC-8: The captured animal is marked usable for the next story (`095`), including mount-capable metadata where applicable; mount control, delivery, housing, and dog rejoin stay in `095`.
- AC-9: Failure/retry is deterministic and repeatable; progress, reset, capture, and status-label transitions are covered by table-driven tests.
- AC-10: Deterministic scene/map tests cover spawn markers, rule markers, skittish failure/knockback, animal reset, capture persistence, status feedback, and existing dog/Ark/throw/cow/platformer/beatemup regressions.

## Behavioral Edge Cases

- Rule trigger before/after completion is ignored after capture; duplicate completion events cannot capture twice.
- Partial progress survives normal movement but resets on wrong approach, hit failure, or explicit reset event.
- Failure knockback moves Noah in world space away from the animal and roots/staggers briefly without leaving map/physics bounds.
- Missing reset marker falls back safely to the animal's spawn point; missing rule markers skip puzzle spawn without crashing the sector.
- Unknown rule/behaviour names or malformed Tiled properties are rejected/skipped safely with defaults.
- Animal already captured in session spawns calm/captured without restarting the wild rule or reset point.
- Status label handles behaviour changes, capture, out-of-range clearing, and repeated approach without duplicate labels.
- Out-of-scope animal recipes/species beyond this first concrete rule.
