# 090-animal-capture-taming-core

**Branch:** `090-animal-capture-taming-core`
**Bounded Context:** Game Logic (`internal/game/entity/actors/animals`, `internal/game/puzzles`, `internal/game/world`, `internal/game/ui/hud`) + Tiled schema (`internal/engine/render/tilemap`)

## Story

As a designer, I want reusable animal behaviour, event-driven taming rules,
puzzle progress, capture/use activation, and behaviour-status feedback, with
automatic taming as the first concrete rule, so future animals can plug in
area, food, or puzzle capture mechanics without rewriting the animal core.

## Acceptance Criteria

- AC-1: Animal behaviour is modeled separately from capture/use lifecycle and supports at least docile and skittish profiles; behaviour changes emit status-change events.
- AC-2: Taming is an event-driven interface with replaceable rule implementations; mechanics feed trigger events and the rule reports progress, completion, or reset; an automatic rule completes without puzzle steps.
- AC-3: Puzzle-backed taming tracks reusable progress, completes once, and resets on failure/reset events; failure never kills Noah or triggers Game Over.
- AC-4: Every animal transitions `Wild → Captured` only when its configured taming rule completes and an explicit capture interaction occurs; the automatic rule uses an approach prompt plus `E`, and passive proximity alone never captures.
- AC-5: Captured animal use is optional and separate: usable animals (companion/mount) activate only by approaching and pressing the companion-action input; non-usable animals can be captured but expose no activation use or prompt.
- AC-6: Animal use activation updates the shared `world.Session` captured/active record; captured and active state persists across scene swaps; automatic dog taming needs no puzzle.
- AC-7: Tiled `Animals` and `Puzzles` object layers expose generic animal/puzzle markers in world space with string properties; missing or unknown fields are safe; no concrete forest map authoring yet.
- AC-8: A world-anchored status label above an animal shows its current behaviour/status; it appears whenever the player is within approach range or the status changes, updates on state change, and clears when out of range or expired. Placeholder styling acceptable.
- AC-9: No engine/kit imports of game packages; new game logic runs in world space using `IsoConfig` dimensions; existing boot-time dog companion, hub, Ark, harvest, throw, and cow behaviour remain unchanged until `091`.
- AC-10: Deterministic unit/headless tests cover behaviour transitions, rule events/progress/completion/reset, activation, session persistence, Tiled parsing, and status visibility.

## Behavioral Edge Cases

- Automatic rule still requires the capture interaction; touching a docile animal on foot does not capture it.
- Repeated `E` press on an already captured animal is a no-op; held key does not recapture or reactivate.
- Activation with no captured/usable animal, unknown ID, or wrong location rejects without session mutation.
- Non-usable captured animal rejects use activation; usable animal activates at most once per interaction.
- Puzzle failure/reset after partial progress clears progress without removing an already captured animal.
- Rule completion with no registered listener or nil rule does not panic and leaves the animal wild.
- Status label appears on approach even when behaviour is unchanged and remains readable over the animal sprite; no duplicate labels per animal.
- Missing Tiled layers/properties, malformed object rects, or unknown behaviour/rule names skip safely with defaults.
- Empty session starts with no captured animals; existing boot-time dog companion wiring remains compatible until `091` replaces it.
- Use prompts and status labels follow existing interaction-prompt conventions; no new engine contract or kit/game coupling.
