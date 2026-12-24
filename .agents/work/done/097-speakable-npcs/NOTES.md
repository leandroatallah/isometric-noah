# NOTES — 097-speakable-npcs

## Design Choices

- Random villagers are defined in `assets/entities/npcs/villagers.json`
  (count range + allowed spawn points per location) so maps stay unchanged
  and the forest gets zero NPCs by omission. Spawn choices use a seeded RNG
  from the location name, so tests repeat.
- The placeholder sprite reuses the Noah images with no name label.
- The kit adds an optional `InteractionPriority` interface. Lower value wins,
  default 0. Villagers return 1, so exits and other default interactables
  beat a villager when both are in range. Existing overlap rules between
  non-NPC interactables do not change.
- The kit remembers the last interactable that started dialogue when it
  supports movement freeze. While that speaker is set, dialogue freezes only
  the speaker and Noah. Dialogues without a speaker keep the old all-body
  freeze so existing callers and tests stay unchanged.
- "Talked" state is stored in `world.Session` keyed by villager ID. It resets
  with a new session. No save/load.

## Risks & Quirks

- `E` press that opens dialogue does not advance it on the same frame because
  interaction is skipped while dialogue is frozen.
- Spawn point coordinates are authored in the data file; if a map changes,
  update the file.
- BaseScene clears the space and actor manager on start, so scene reloads do
  not duplicate villagers.

## Future

- Named story NPCs, individual sprites, Ark plot events, and complex dialogue
  trees can be added later using the same data lines and existing dialogue
  manager.

## Playtest

- Enter hub and Ark site several times; check 0-2 wandering humans, `[E] Talk`
  in touch range, exit prompt wins near exits, dialogue freezes only Noah and
  that NPC, other actors keep moving.
