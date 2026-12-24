# 097-speakable-npcs

**Status:** 📋 Backlog — Story ready for human review
**Bounded Context:** Game Content (Tiled maps, `assets/entities/npcs`, `internal/game/entity/actors/npcs`, `internal/game/scenes/phases/isometric`, `internal/kit/scenes/phases/isometric`, `internal/game/world`)

## Story

As a player, I want ordinary human NPCs at the farm and the Ark site that
wander and can talk with Noah, so the world feels alive. Named story NPCs
and Ark plot events come in a later task.

## Decisions (from human answers)

1. **Who:** basic human NPCs only. They have no names and stand for ordinary
   people. They are random.
2. **Where:** zero to two random NPCs on the farm hub and on the Ark site.
   The forest has no random NPCs. Named story NPCs can be added later.
3. **Text and art:** placeholder art and placeholder lines are fine.
4. **Dialogue rule:** a basic NPC usually says the same line(s) every time.
   A complex dialogue needs a data definition and uses the existing speech
   logic (`DialogueManager`).
5. **Effect:** dialogue only. No gameplay effect.
6. **Input:** `E` in touch range, with the existing `[E] …` prompt.
7. **Movement:** NPCs wander and do not block player movement.
8. **Freeze:** dialogue freezes only the NPC and Noah. The rest of the world
   keeps moving.
9. **Overlap:** when an exit is in range, the exit wins over an NPC.
10. **Memory:** "talked" state persists in the session. No save/load.
11. **Sprite:** one shared generic NPC sprite for now. Individual sprites can
    come later.
12. **Scope:** generic NPCs only. No Ark plot events (God, taunting
    neighbors) in this task.

## Game Context (current behavior)

- The isometric scene finds the nearest eligible interactable and draws its
  highlight outline. `E` is the interact key and is edge-triggered.
  Interactables implement `CanInteract` and `InteractionPrompt`. The HUD
  adds the `[E]` prefix.
- Maps spawn NPCs from the Tiled `NPCs` layer through `InitIsometricNpcMap`.
  Today that layer only registers `COW`. `GetNpcsPositionID()` reads
  `npc_type` and `body_id` and auto-generates an ID when `body_id` is missing.
- `CowNPC` already does seeded random wander near a spawn point. Its body is
  a normal character body.
- Dialogue uses `DialogueManager.ShowMessages` in the bottom box. Today it
  freezes movement of **all** `dialogueFreezable` bodies in the space. It
  also blocks interaction while it speaks. Confirm advances lines.
- Session state lives in `world.Session` and survives scene and location
  swaps.
- Available sprites: `dog.json`, `cow.json`. No human NPC sprite exists yet.
- Existing maps: `noah-forest.tmj` (NPCs layer, `COW`), `noah-ark-site.tmj`
  (NPCs layer), `kenney-isometric-farm.tmj` (NPCs layer, `farm_dog` spawn
  marker).

## Acceptance Criteria

### NPC type, data, and spawn

- [ ] AC-1: A new generic human NPC type (for example `VILLAGER`) is
      registered in `InitIsometricNpcMap`. It uses one shared placeholder
      human sprite JSON in `assets/entities/npcs/`. It has no name label.
- [ ] AC-2: The human NPC has a seeded random wander near its spawn point,
      like `CowNPC`, and its body is non-obstructive: it never blocks Noah
      or other actors.
- [ ] AC-3: On scene start, the hub and the Ark site each spawn 0 to 2 random
      basic human NPCs. The count range and the allowed spawn markers live in
      data (Tiled layer or a data file), not hardcoded scene logic. The forest
      spawns no random human NPCs.
- [ ] AC-4: Each NPC spawns once per scene load at a valid walkable marker.
      A scene reload or location swap does not duplicate an NPC. Random
      selection has an injectable seed so tests repeat the same result.
- [ ] AC-5: Malformed NPC data, an unknown `npc_type`, or a missing sprite
      JSON is logged and skipped. It does not crash the scene or stop other
      NPCs from spawning.

### Interaction and dialogue

- [ ] AC-6: In touch range, the NPC becomes an eligible interact target with
      the highlight outline and the prompt `[E] Talk`. The prompt and
      outline hide when Noah leaves range or while dialogue is active.
- [ ] AC-7: One `E` press edge in range opens the NPC dialogue in the
      existing bottom dialogue box. It does not advance, close, or reopen
      the dialogue on the same press. Confirm advances lines. Control returns
      when dialogue closes.
- [ ] AC-8: A basic NPC repeats the same line(s) every talk. The line text
      comes from data. A complex dialogue can be defined per NPC in data and
      runs through the existing `DialogueManager` speech logic.
- [ ] AC-9: While NPC dialogue is open, only Noah and the talking NPC stop
      moving. Other actors keep updating and moving. Interaction is blocked
      while dialogue is open. This replaces the current all-actor dialogue
      freeze; existing dialogue callers (cow homecoming and similar) keep
      their own behavior and tests are updated to match.
- [ ] AC-10: When an exit is in range, the exit wins the interact target,
      even if an NPC is closer. Existing exit prompt and routing do not
      change. An NPC is the target only when no exit is eligible.
- [ ] AC-11: Talking to an NPC has no gameplay effect. It does not change
      materials, Ark progress, animal records, companion slot, or capture,
      activation, mount, harvest, or exit state.
- [ ] AC-12: The "talked to this NPC" state persists in `world.Session`
      across scene and location swaps and resets on a new session. No
      save/load is added.

### Tests and scope

- [ ] AC-13: Deterministic headless tests cover spawn count and valid
      locations, forest spawns none, seeded wander and non-blocking body,
      prompt and range, `E` press edge, dialogue open/advance/close, freeze
      of only Noah and the talking NPC, exit priority over an NPC, repeated
      line, session persistence, and malformed data handling.
- [ ] AC-14: Existing dog tutorial, cow taming/return, farm roster,
      harvest, Ark construction, map routing, and interaction tests still
      pass.
- [ ] AC-15: Out of scope: named story NPCs, individual NPC sprites, final
      art, Ark plot events (God, taunting neighbors), save/load, quests,
      combat, obstacle pathfinding, voice, and sound.

## Notes

The story is ready for human review. After approval, start the story with
`bash scripts/story.sh start 097-speakable-npcs` and let the Spec Engineer
write `SPEC.md`.
