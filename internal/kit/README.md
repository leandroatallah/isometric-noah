# Kit Module

The `kit` layer provides genre-reusable concrete implementations for 2D games
built on `internal/engine`, with first-class support for Isometric Noah's
diamond-grid isometric genre. It sits between the engine abstractions and the
project-specific `internal/game` layer.

**Dependency rule:** `kit` may import `internal/engine/...`; it must never import
`internal/game/...`.

## Packages

- `isometric/`: `IsoConfig` plus `WorldToScreen`, `ScreenToWorld`, and
  `IsoDepth` for classic diamond-grid projection. Pure integer math; no engine
  or Ebitengine dependency. See
  [ADR-010](../../docs/adr/ADR-010-isometric-projection.md).
- `actors/`: Composable character traits (`MeleeCharacter`, `ShooterCharacter`,
  `DeathBehavior`). Embed independently.
  - `isometric/`: `IsoCharacter` — actor wrapper that moves in world XY and
    exposes projected screen coordinates.
  - `platformer/`: `PlatformerCharacter`, `PlatformerActorEntity`, and
    `PreparePlatformer` factory. Kept as a framework sample/regression fixture.
  - `beatemup/`: `BeatEmUpCharacter` and altitude-aware actor traits.
- `skills/`: Physics-linked actor abilities (`IsoMovementSkill`,
  `EightDirectionalMovementSkill`, `JumpSkill`, `DashSkill`,
  `HorizontalMovementSkill`, `ShootingSkill`, `ClickToMoveSkill`) plus a JSON
  `FromConfig` factory. Game-specific skills are appended through
  `SkillDeps.GameSkills` so kit never imports `internal/game` (see
  [ADR-006](../../docs/adr/ADR-006-engine-game-layer-separation.md)).
- `scenes/phases/isometric/`: `IsoPhaseScene` — projection install, iso draw
  order, camera follow, and shadow projection.
- `scenes/phases/platformer/` and `scenes/phases/beatemup/`: genre scene
  implementations used by the sample phases; the iso scene composes the
  beat-em-up scene for physics, pause, sequences, and goals.
- `combat/`: Weapon inventory, projectile lifecycle, melee controller, and
  faction-gated damage. See [`combat/README.md`](combat/README.md).
- `states/`: Genre-reusable `ActorState` implementations, parameterised on the
  caller's enum to avoid coupling to one game's state vocabulary.
- `ui/speech/`: `speech.Manager` — the dialogue orchestrator. Speech primitives
  live in `internal/engine/ui/speech/`.
- `render/shadow/`: Oval ground shadows for airborne actors.
- `deckbuilder/`: Optional drafting utility, not used by Isometric Noah.

## Placement rule

A component belongs in `kit` when 80%+ of games in this genre would use it
as-is. If it is specific to Isometric Noah's art, levels, or rules, it belongs in
`internal/game/`. See
[ADR-006](../../docs/adr/ADR-006-engine-game-layer-separation.md).
