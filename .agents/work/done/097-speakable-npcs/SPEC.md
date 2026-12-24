# SPEC — 097-speakable-npcs

## Goal

Add generic human NPCs that spawn randomly (0-2) at the farm hub and Ark site,
wander without blocking Noah, and talk with `E` through the existing dialogue
box. Dialogue freezes only Noah and the talking NPC. Exits win over NPCs.

## Data

- `assets/entities/npcs/villager.json`: placeholder human sprite (Noah images,
  idle/walk, 4 facings, 32x32 body). No name.
- `assets/entities/npcs/villagers.json`:
  `lines` (default talk lines) and `locations` keyed by location
  (`hub`, `ark_site`), each with `min`, `max`, `spawn_points` (`x`, `y`).
  Forest has no entry.

## Game NPC package (`internal/game/entity/actors/npcs`)

- `VillagerConfig{ID, X, Y, Lines, OnTalk, Seed}`.
- `NewVillagerNPC(ctx, cfg, spec) (*VillagerNPC, error)`:
  loads `villager.json`, creates `IsoCharacter`, `ClearSkills`, `SetMaxSpeed(0)`,
  `SetIsObstructive(false)`, sets position/ID, `RefreshCollisions`.
- `VillagerNPC`:
  - `Update(space)`: wander like `CowNPC`, then `IsoCharacter.Update(space)`.
    Wander stops while `Immobile()`.
  - `CanInteract(player)`: collision rects overlap with margin
    `VillagerInteractRange = 32`.
  - `Interact(player)`: if in range, `DialogueManager.ShowMessages(lines,"bottom",0)`
    then `OnTalk(ID())`. No other state changes.
  - `InteractionPrompt() string = "Talk"`.
  - `InteractionPriority() int = 1` (defers to default priority 0 interactables
    such as exits).
  - `SetRandomSeed`, `SetWanderRadius`, `WanderRadius`, `Moving`, `Lines`.
- `VillagerDataPath`, `LoadVillagerData(fs, path)` (validates min/max/spawn
  points/lines), `PickVillagerSpawns(data, location, seed) []VillagerSpawnPoint`
  (deterministic distinct picks), `VillagerSeed(location) int64`.
- `InitIsometricNpcMap`: add `VillagerNpcType = "VILLAGER"` factory using the
  data file lines.

## Scene spawn (`internal/game/scenes/phases/isometric/villagers.go`)

- `spawnVillagers(ctx, ts, session)` called from `initSceneActors` after the
  farm roster.
- Loads data; on error logs and returns (no crash).
- Picks spawns with `VillagerSeed(location)`.
- Creates IDs `villager_<location>_<i>`; logs and skips a failed villager.
- Adds body to `ts.PhysicsSpace()` and registers in `ActorManager`.
- `OnTalk` calls `session.MarkNPCTalked(id)`.
- No entry for forest => zero villagers there.

## Session (`internal/game/world/session.go`)

- `talkedNPCs map[string]bool` in `Session`, created in `NewSession`.
- `MarkNPCTalked(id) bool` (nil session/empty id rejected) and
  `NPCTalked(id) bool`.

## Kit scene changes (`internal/kit/scenes/phases/isometric`)

- `interaction.go`:
  - Optional interface `InteractionPriority { InteractionPriority() int }`.
    Lower value wins; default 0. Ties use nearest, then first body.
  - `handleInteraction`: before `target.Interact(player)`, if target satisfies
    `dialogueFreezable`, store it as `s.dialogueSpeaker`.
- `scene.go`:
  - Field `dialogueSpeaker dialogueFreezable`; reset in `OnStart`.
  - `setDialogueMovementFrozen(true)`: if `dialogueSpeaker != nil`, freeze
    only the speaker and the player; otherwise keep the existing all-body
    freeze (existing callers without a speaker are unchanged).
  - After dialogue ends and bodies unfreeze, clear `dialogueSpeaker`.

## Acceptance Criteria Map

- AC-1 `villager.json`, `VillagerNpcType` in `InitIsometricNpcMap`.
- AC-2 wander, non-obstructive body.
- AC-3 data-driven count/spawn points; hub/ark only.
- AC-4 deterministic spawn, BaseScene clear avoids duplicates.
- AC-5 malformed data/sprite logged and skipped.
- AC-6 prompt/outline in range via `CanInteract`/`InteractionPrompt`.
- AC-7 `E` edge opens dialogue; scene blocks interaction while frozen.
- AC-8 repeat lines from data via `ShowMessages`.
- AC-9 speaker-only freeze (kit scene + game test).
- AC-10 `InteractionPriority` gives exits priority over villagers.
- AC-11 no gameplay state changes on talk.
- AC-12 `Session` talked state.
- AC-13/14 tests and regressions.
- AC-15 out of scope unchanged.

## Tests

- `npcs/villager_test.go`: loader validation, deterministic spawn picks,
  actor create/non-obstructive/wander/interact/prompt/priority.
- `scenes/phases/isometric/villagers_test.go`: hub/ark/forest spawns, no
  duplicates, E dialogue, repeat lines, freeze only player+NPC, exit priority,
  session persistence, malformed data skip.
- `kit/scenes/phases/isometric/interaction_test.go`: priority picks
  lower-priority value regardless of distance.
- `world/session_test.go`: talked state persistence/reset.
