# 094-tameable-animal-puzzle

**Branch:** `094-tameable-animal-puzzle`
**Bounded Context:** Game Logic (`internal/game/entity/actors/animals`, `npcs`, `puzzles`, `world`, `scenes/phases/isometric`, `app`) + `internal/engine/input` (two new commands: `Call` and `Shout`) + Tiled map content

## Story

As Noah, I want to read a wild cow's mood and tame it with calm approaches and
calls, then capture it, so I learn how animal behaviour and mood work without
combat or Game Over.

## Refinement Decisions (2026-12-22)

- **Sector:** the forest (existing phase `4`, unlocked when the Ark is
  complete). The dog tutorial stays at the forest end. The cow is a second map
  animal in the forest. No new location, phase ID, map, or routing rule.
- **Animal:** the cow. The existing `CowNPC` actor is adapted to host the
  `animals.Animal` model, mood, reset point, and capture interaction. The hub
  cow stays as a decorative placeholder.
- **Two vocal actions:** `Call` on `F` and `Shout` on `G`. Both are
  edge-triggered. Different animals respond to different actions. The cow uses
  the call rule. Shout is a separate action for later animals; shouting at the
  cow startles it and fails the attempt.
- **Mood and call rule:** the cow has a skittish behaviour profile and a mood:
  docile, stressed, or hostile. Alertness and speed set the mood. It is docile
  while Noah is outside its awareness radius. When Noah walks into the
  awareness radius, it becomes stressed. A call (`F`) in call range while it is
  stressed calms it to docile and emits `TriggerStep` for the next authored
  step (`call_1`, `call_2`, `call_3`). Noah must then leave the awareness
  radius and approach again for the next step. After three calm calls the rule
  is complete, the cow is tame, and an explicit `E` near the cow captures it.
- **Failure:** dashing inside the awareness radius, stepping into the spook
  radius, or shouting at the cow makes it hostile. The rule emits
  `TriggerFailure`: progress clears, the cow resets to its reset point, and
  Noah gets brief knockback and stagger. Noah moves out of the awareness
  radius; the cow returns to docile and he can try again. A slow approach is
  required.
- **Tutorial:** the cow teaches animal behaviour and mood. Labels show the
  current mood, call progress, and prompts. The tutorial text explains the mood
  changes and the difference between call and shout.
- **Progress state:** stored in `world.Session` per animal ID, so partial
  progress survives forest scene swaps and re-entry. Failure, reset, and
  capture clear it. Mood is runtime state and is not stored.
- **Rejected options:** thrown rocks are not a taming action. Food is not used
  now because it needs a new food item, inventory, and harvest source. Dog
  herding needs new dog AI and pathing. Call and shout reuse `StepRule`,
  trigger events, session records, and the cow actor.
- **Out of scope:** another animal that uses shout, food items, dog herding,
  and other species.

## Acceptance Criteria

- AC-1: The forest (phase `4`, unlocked by Ark completion) is the first tameable-animal sector and holds the cow content. Hub, dog-tutorial, and Ark-site flows stay intact. No new location, phase ID, or routing rule is added.
- AC-2: Two new edge-detected player commands are added: `Call` on `F` and `Shout` on `G`. Held keys do not repeat. Neither key conflicts with `E` interact/capture/exit, `C` activation, `X` throw, `Q` weapon previous, `Z` melee, or `Shift` dash.
- AC-3: The animal model has a mood state (docile, stressed, hostile) separate from the behaviour profile and capture lifecycle. The cow starts docile, becomes stressed when Noah enters its awareness radius at walk speed, becomes docile again on a valid call, and becomes hostile on a too-fast approach, spook-radius entry, or shout. Mood changes emit status events.
- AC-4: The cow's call rule is implemented end-to-end through the `090` `TamingRule` interface and existing puzzle triggers with authored steps `call_1`, `call_2`, `call_3`. A call in range while the cow is stressed emits `TriggerStep` for the next step and calms the cow. A call while the cow is docile, out of range, complete, or captured does nothing. After a call, Noah must leave the awareness radius and approach again before the next call can advance progress. After three steps the rule reports complete once.
- AC-5: A too-fast approach (dash inside the awareness radius), entry into the spook radius, or a shout near the wild cow makes it hostile and emits `TriggerFailure`. Progress clears, the cow resets to its reset point, and Noah gets brief knockback/stagger in world space away from the cow. When Noah leaves the awareness radius, the cow returns to docile and the attempt can repeat. There is no death, Game Over, material loss, or broken session.
- AC-6: The tameable cow spawns in the forest from a Tiled `Animals` marker with `animal_type=cow`, `behaviour=skittish`, `use=mount`, the call rule with authored steps, authored awareness/spook ranges, and an authored reset point. The `Animals` marker parser accepts these values and keeps `dog`/`automatic` behavior unchanged. The hub cow remains decorative.
- AC-7: The cow shows its mood label (Docile, Stressed, Hostile), call progress ("Calm 1/3"), and prompts ("Call cow [F]" while stressed in range, "Capture cow [E]" when complete in range, and a back-away hint while hostile) with readable placeholder styling. A short tutorial text explains the mood changes and the difference between call and shout. Labels update on mood, progress, and lifecycle changes.
- AC-8: Partial call progress is persisted in `world.Session` per animal ID and survives forest scene swaps and re-entry. Completion is emitted once. Complete rule plus explicit `E` in range moves `Wild → Captured`, persists the captured cow in `world.Session`, and leaves the cow calm/docile with no further spook, knockback, or reset.
- AC-9: Captured state and rule completion survive scene swaps and forest re-entry; a captured cow cannot be recaptured or reset to wild. A captured cow in the session spawns calm/captured without restarting the wild rule or reset point. The captured cow is marked usable for `095` (`use=mount` metadata from the marker); mount control, delivery, housing, and dog rejoin stay in `095`.
- AC-10: Failure/retry is deterministic and repeatable; mood transitions, call steps, retreat-and-reapproach gating, failure paths, reset, knockback, capture, and status-label transitions are covered by table-driven tests.
- AC-11: Deterministic scene/map tests cover the forest cow marker, mood and call behavior, out-of-range and docile calls, shout and too-fast failure, knockback, reset to the reset point, progress and capture persistence across forest re-entry, status feedback, and existing dog/Ark/throw/cow/platformer/beatemup regressions.

## Behavioral Edge Cases

- Call and shout are edge-triggered: held `F` or `G` does not repeat. Call events after completion or after capture are ignored; duplicate completion events cannot capture twice.
- Calling while the cow is docile, inside the spook radius, or out of call range does nothing and shows no progress. Calling while the cow is hostile does nothing.
- After a successful call, the cow stays docile until Noah leaves the awareness radius; entering the awareness radius again makes it stressed and enables the next call step.
- Partial progress survives normal movement and leaving/re-entering the forest; it resets on too-fast approach, spook-radius entry, shout, or explicit reset event, and clears on capture. Mood is not stored; a re-entered forest cow spawns docile at its reset point unless it is captured in the session.
- Failure knockback moves Noah in world space away from the cow and roots/staggers briefly without leaving map/physics bounds. It does not damage or kill Noah.
- Missing reset point falls back safely to the cow's spawn point; missing or invalid call steps skip the cow spawn without crashing the sector.
- Unknown rule/behaviour/animal names or malformed Tiled properties are rejected/skipped safely with defaults; dog/automatic markers stay unchanged.
- Captured cow in session spawns calm/captured without restarting the wild rule or reset point.
- Status label handles mood and progress changes, capture, out-of-range clearing, and repeated approach without duplicate labels.
- Hub cow placeholder and charged rock throw regressions stay green.
- Out of scope: another animal that uses shout, food-item inventory, dog-herding rule, and animal recipes beyond this first call rule.
