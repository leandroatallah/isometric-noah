# Firefly Boilerplate — Historical Memory (Stories 001–077)

**Scope:** decisions and reusable results from the Firefly / karate-boomer era
(stories `001`–`077`). Isometric work (`078` and later) is not part of this file.

**What this file is:** read-only memory for new projects built on the Firefly
boilerplate. It records why the shared code looks the way it does.

**What this file is not:** a plan, a backlog, or a full copy of the old stories.
The source folders live in the Firefly repository under `.agents/work/done/`.
Open a story folder there when you need exact acceptance criteria or tests.

**Rules:**
- New projects copy this file only, not the old story folders, epics, or game code.
- New projects start their own story IDs from `001`.
- Archived IDs are never reused. `001`–`077` in this file always mean Firefly stories.
- Check the linked ADRs and code before changing a rule below.

---

## Eras

| IDs | Theme |
|---|---|
| `001`–`021` | Platformer foundation, shooting, tests, godoc, ADR foundation |
| `022`–`045` | Weapon system, projectiles, VFX, inventory, melee, debug channels |
| `046`–`055` | Three-layer split: move generic states, actors, combat, skills, UI, phases into `kit` |
| `056`–`077` | Beat-em-up movement/altitude/depth, thin phase scenes, JSON actor data, debug tooling, connection items, pointer/UI widgets |

---

## Lasting Architecture Decisions

The ADRs in `docs/adr/` are the primary source. These are the decisions from the
stories that shaped them.

1. **Three layers: `game` → `kit` → `engine`** (`046`–`055`, ADR-006).
   - `engine` holds contracts and generic systems. It must not import `kit` or `game`.
   - `kit` holds genre-reusable implementations. It must not import `game`.
   - CI guard tests check dependencies with `go list -deps`.
   - When engine code needed a concrete dialogue type, `052` introduced a
     contract in `internal/engine/contracts/dialogue/` and moved the concrete
     manager to `kit/ui/speech`. Do this instead of reaching across layers.
2. **Physics layers: Space / Body / MovementModel** (`053`, `057`, ADR-004).
   - Movement models are passive: they apply velocity and resolve collisions.
   - Skills translate input into velocity or impulses.
   - Actor states own lifecycle decisions.
3. **Composite grounded sub-state machine** (`006`, ADR-005).
   - Grounded behaviour is explicit sub-states (`Idle`, `Walking`, `Ducking`,
     `AimLock`) instead of one large `handleState` switch.
4. **State lifecycle is owned by states** (`042`, ADR-009).
   - `MeleeAttackState` fires the weapon, spawns VFX, and applies the hitbox.
   - `Player.Update` does not call weapon methods directly.
   - Per-actor state instances use `SetStateInstance` (ADR-009).
   - Extensible transitions use `StateContributor` (ADR-008).
5. **FP16 fixed-point positions** (`001`–`077`, ADR-001, ADR-007).
   - Scale is 16, not 65536. Use `fp16.From16` / `fp16.To16`.
   - Never cast gameplay floats into state.
6. **Input is defined in engine, bound by game** (`014`).
   - `PlayerCommands` is the engine shape. `ReadPlayerCommands` is the default.
   - The game injects its own reader for remapping or gamepad.
   - Do not hardcode Ebitengine keys inside skills.
7. **Skills are split from contracts** (`050`, `051`).
   - `internal/engine/skill/` declares skill contracts.
   - `internal/kit/skills/` holds concrete platformer and beat-em-up skills.
   - `internal/engine/physics/skill/` was removed; a guard test asserts it stays gone.
8. **Combat lives in kit** (`049`, `022`–`045`).
   - `kit/combat/` owns faction, inventory, weapon, melee, and projectile manager.
   - Engine keeps only combat contracts (`contracts/combat/`, `contracts/projectile/`).
9. **Genre phases live in kit** (`055`, `059`).
   - `kit/scenes/phases/platformer` and `kit/scenes/phases/beatemup` own the
     Update/Draw loop.
   - `internal/game/scenes/phases/` is a thin factory (~30 lines) that injects
     game types through `BuildPlayer[T]` and an `Options` struct.
   - A debug-draw hook is a closure, not a new interface.
10. **Altitude is an engine axis** (`053`, `061`).
    - `Body` and `Movable` carry an `Altitude` axis. Screen Y = `Y - Altitude`.
    - 2D bodies without altitude keep zero and are unaffected.
    - Beat-em-up gravity runs on the altitude axis. Grounded means `Altitude() <= 0`.
    - Jump is an external impulse (`SetVAltitude16(-N)`), not model input.
11. **Depth-aware 2.5D collision** (`062`, `069`).
    - `space.HasCollision` gates collisions through the structural
      `DepthLaneBody` interface (`GroundY()`, `LaneHalfWidth()`).
    - Lane width is per body, derived from its world-Y height.
    - `ObstacleRect` and the beat-em-up character implement it.
12. **Genre movement is data** (`024`, `027`, `058`, `064`, `067`, `068`, `070`).
    - Skills and movement come from JSON config and schemas.
    - Actor JSON carries optional per-state `hitbox_frames`, `render_offset`,
      `footprint_rect`, and `x_flipped`.
    - Optional numbers use pointers (`*int`) so explicit `0` differs from unset.
    - Render offsets change the sprite only; body and collision rects do not move.

---

## Story Index (001–077)

| ID | Story | Result / decision | Key location |
|---|---|---|---|
| 001 | Hitbox resize fixed bottom | Pure `ResizeFixedBottom` / `ResizeFixedTop`; input rect not mutated; height ≤ 0 gives zero-height rect | `engine/physics/body` |
| 002 | Last-pressed-wins input | Most recent horizontal key wins; releasing one falls back to the held key; injectable, no globals | `engine/input` |
| 003 | Player duck state | Duck halves hitbox from the bottom, stops horizontal velocity, blocks jump, stands only with ceiling clearance | `kit/states` (was game states) |
| 004 | Tween dash deceleration | `InOutSine` from `DashSpeed` to 0 over ~300 ms; gravity suspended; duck-height hitbox; wall block; one air dash per jump; cooldown | `kit/states`, `engine/physics/tween` |
| 005 | One-way platform drop-through | Down + jump disables solidity for at least one frame until below the top; never adds jump velocity; not on solid platforms | `engine/physics/movement` |
| 006 | Composite grounded state | Grounded becomes Idle/Walking/Ducking/AimLock sub-states; explicit and testable | `kit/states`, ADR-005 |
| 007 | Scene freeze frame | Contract-driven full-scene hit-stop hook; interacts with dash and state transitions | `engine/scene` |
| 008 | Bullet spawn offset toggler | Alternates spawn Y offset +N/−N without extra state; moved to engine skill in 011 | `engine/physics/skill` (later `kit/skills`) |
| 009 | Variable jump height | Jump height depends on hold time (jump-cut); foundational platformer feel | platformer jump skill |
| 010 | Player shooting skill | Cuphead-style continuous fire; bullet spawn uses fp16; reuses `OffsetToggler` | game states, then refactored in 011 |
| 011 | Shooting as engine skill | Shooting becomes explicit actor states (`IdleShooting`, etc.); `Shooter` contract unchanged; `OffsetToggler` relocated | `engine/physics/skill` |
| 012 | Eight-direction shooting | 8 directions; diagonals use `0.707` so speed matches straights; per-direction sprites | shooting skill, assets |
| 013 | golangci-lint violations | Lint runs clean as a real gate | repo-wide |
| 014 | Centralize player input commands | `PlayerCommands` shape in engine with default reader; game overrides bindings | `engine/input` |
| 015 | `handleState` tests | State machine transitions covered by table tests | `engine/entity/actors` |
| 016 | Phases scene tests | Core phase lifecycle and goal tracking covered | game phases |
| 017 | Sequences command tests | Untested sequence commands covered | `engine/sequences` |
| 018 | I18n manager tests | Translation load and lookup covered | `engine/data/i18n` |
| 019 | Godoc for contracts | All contract interfaces documented | `engine/contracts` |
| 020 | Godoc for actors | Package doc and field comments for the actor state machine | `engine/entity/actors` |
| 021 | ADR foundation | Created `docs/adr/` for the key non-obvious choices; later extended to ADR-010 | `docs/adr` |
| 022 | Weapon system | Weapon decoupled from skill and scene; `ProjectileWeapon` stores projectile type, resolved at spawn | `kit/combat/weapon` |
| 023 | Projectile manager | Central spawn/update/draw/despawn; plain slice first (pooling deferred); collision via `BodiesSpace` | `kit/combat/projectile` |
| 024 | JSON-driven skills config | Skills and parameters loaded from JSON with schema validation | `assets`, `engine/data/schemas` |
| 025 | Weapon inventory | Inventory tracks owned weapons and selection | `kit/combat/inventory` |
| 026 | Inventory-aware shooting | Shooting skill reads the active weapon from inventory | `kit/skills` |
| 027 | Skill factory | Factory builds skills from JSON config; uniform model constructor signature kept | `engine/skill`, `kit/skills` |
| 028 | Dual weapon setup | Two weapon sets can be configured and switched through the inventory | `kit/combat` |
| 029 | Weapon item collectible | World item grants a weapon on pickup | game/kit items |
| 030 | Muzzle flash VFX | Muzzle flash spawns at fire position, configured on the weapon | weapon config, VFX |
| 031 | Impact VFX | Projectile hit spawns impact effect | projectile manager, VFX |
| 032 | Out-of-bounds VFX | Projectile lifetime and out-of-bounds despawn spawn a VFX; lifetime is config | `kit/combat/projectile` |
| 033 | Combat particle definitions | Shared particle presets in `assets/particles/vfx.json`; 1-bit palette; additive foundation | `assets/particles/vfx.json` |
| 034 | Projectile spawn offset | Configurable spawn offset in fp16 (`1 px = 16 units`), aligned to the weapon sprite | weapon config |
| 035 | VFX in projectile manager | Optional VFX manager setter; effects on `OnTouch`, `OnBlock`, out-of-bounds; `SpawnPuff` with fp16 conversion | `kit/combat/projectile` |
| 036 | VFX combat config | Projectile config names VFX effect keys; muzzle flash stays in weapon config | projectile config |
| 037 | Per-state spawn offset | Each actor state can define its own projectile spawn offset; additive, no breaking callers | actor JSON / weapons |
| 038 | Projectile damage on hit | Projectiles damage actors and destructibles through `Damageable`, with faction/owner checks | `kit/combat`, contracts |
| 039 | Enemies shoot projectiles | `EnemyShooter` trait lets enemies fire with faction filtering | `kit/combat`, `kit/actors` |
| 040 | Player melee attack | Close-range melee on `Z`; separate melee controller and hitbox | `kit/combat/melee` |
| 041 | Melee combo chain | Up to 3 chained melee attacks with a combo window | `kit/combat/melee`, states |
| 042 | Melee state-driven | `MeleeAttackState` owns fire, VFX, hitbox active window and hit application; `returnTo` resolved dynamically; `Player.Update` stripped of weapon calls; per-actor state install | `kit/states/melee_state.go`, ADR-009 |
| 043 | Weapon hitbox debug viz | `--collision-box` also draws projectile boxes and the active melee hitbox | debug draw, game wiring |
| 044 | Debug channels | Named channels in `engine/debug`, off by default, enabled by JSON config; no per-frame log spam or production overhead | `engine/debug` |
| 045 | Projectile vs projectile | Projectiles pass through projectiles; filtering at collision layer, deterministic; per-type opt-in for future explosive types | `engine/physics/space`, projectile |
| 046 | Kit layer validation | Moved `IdleSubState` to `kit/states`; CI checks engine has no kit/game deps and kit has no game deps; ADR-006 amended | `kit/states`, layer guard test |
| 047 | Migrate states to kit | Remaining platformer states (`Walking`, `Ducking`, `AimLock`, `Grounded`, `Dash`, `MeleeAttackState`) moved to `kit/states` | `kit/states` |
| 048 | Kit actor archetypes | `PlayerDeathBehavior`, `ShooterCharacter`, `MeleeCharacter` traits in `kit/actors`; game-specific touch logic stays in game | `kit/actors` |
| 049 | Move combat to kit | Faction, inventory, weapon, melee, projectile moved to `kit/combat`; melee trait and state wrapper in kit | `kit/combat`, `kit/actors`, `kit/states` |
| 050 | Move weapon/skills to kit | Engine keeps `engine/skill` contracts only; concrete skills move to `kit/skills`; old `engine/physics/skill` deleted with guard test | `engine/skill`, `kit/skills` |
| 051 | Kit skills system | Closed as already implemented in commit `0448950`: contracts in `engine/skill`, implementations in `kit/skills` | `engine/skill`, `kit/skills` |
| 052 | Kit UI split | Only dialogue `Manager` moved to `kit/ui/speech`; new `contracts/dialogue` interface; HUD, menu, speech primitives stay in engine; kit re-exports speech ID constants; missing tests were ported to hold the 80% gate | `kit/ui/speech`, `engine/contracts/dialogue` |
| 053 | Altitude engine foundation | `Altitude` added to `Body`/`Movable`; screen Y = `Y - Altitude`; existing 2D bodies unaffected; platformer actor relocation recommended as 054 | `engine/physics/body`, `engine/contracts/body` |
| 054 | Platformer actor to kit | `engine/entity/actors/platformer` moved to `kit/actors/platformer`; pure relocation | `kit/actors/platformer` |
| 055 | Kit genre phase scenes | `PlatformerPhaseScene` and `BeatemupPhaseScene` in `kit/scenes/phases`; games compose a scene instead of copying `internal/game`; pause menu reusable | `kit/scenes/phases` |
| 056 | Eight-dir movement skill | `EightDirectionalMovementSkill` calls `OnMove*`; input-block guard first; immobile zeroes both axes; no genre-specific movement model import | `kit/skills` |
| 057 | Beat-em-up movement model | 8-direction ground-plane model with obstacle tiles, tilemap-edge clamp, no Y gravity, 2D speed cap, friction both axes; model stays passive; TopDown speed-cap bug noted, not fixed | `engine/physics/movement` |
| 058 | Wire beatemup movement | `BeatEmUpCharacter` uses the 8-dir skill and model; camera bounds from tilemap; `Movement.Mode == "eight_dir"` selects it | `kit/actors/beatemup`, schemas |
| 059 | Thin game phase scenes | Full Update/Draw loop lives in kit scene; game phase is a ~30-line factory using generic `BuildPlayer[T]` and `Options`; debug hook is a closure; old low-level constructors kept | `kit/scenes/phases`, game phases |
| 060 | HTML report generator | Go report generator with a shared base template for diffs, docs, plans | `scripts/gen-diff` / `docs/gen-html-reports.md` |
| 061 | Altitude jump ground detection | Beat-em-up model integrates altitude gravity via `VAltitude16`; grounded is `Altitude <= 0`; jump is an external impulse; grounded bodies short-circuit | `engine/physics/movement` |
| 062 | Depth-aware collision | `space.HasCollision` gates 2.5D collisions with structural `DepthLaneBody`; lane half-width is per body; gate kept in engine | `engine/physics/space` |
| 063 | Shadow component | Oval shadow at ground `(X, GroundY)`; linear scale with altitude; package utility in `kit/render/shadow`, single draw seam, no new contract | `kit/render/shadow` |
| 064 | Beat-em-up footprint rect | Per-state `footprint_rect` in actor JSON; `BeatEmUpCharacter` overrides `CollisionPosition()` to use feet rect for world collision; zero-size = absent; no facing mirror | `kit/actors/beatemup`, schemas |
| 065 | Beat-em-up jump skill | `BeatEmUpJumpSkill` triggers altitude jumps with coyote time, buffering, jump-cut; factory branches on `Movement.Mode`; ground check via altitude | `kit/skills` |
| 066 | Airborne state transitions | Jumping, Falling, Landing states follow altitude-axis flight | `kit/states`, `kit/actors/beatemup` |
| 067 | JSON hitbox active frames | Optional per-state `hitbox_frames` in actor JSON; per-actor melee timing without changing shared weapon data | `engine/data/schemas`, actor builder |
| 068 | JSON sprite render offset | Optional per-state `render_offset`; visual nudge only, body and collision rects unchanged | actor JSON, `engine/entity/actors` |
| 069 | Depth lane body impl | `ObstacleRect` and beat-em-up character implement `DepthLaneBody`; `GroundY` is world-Y bottom edge; lane width derives from world-Y height; closes false collisions from any caller | `engine/physics/body`, `kit/actors/beatemup` |
| 070 | Render offset facing wiring | `SpriteOffset.XFlipped *int` (`x_flipped`); pointer keeps explicit 0 separate from unset; `SetRenderOffset` takes both facing X values; platformer constructor also applies render offsets | `engine/data/schemas`, `engine/entity/actors`, `kit/actors/platformer` |
| 071 | Slow-motion debug mode | CLI flag sets configurable slow motion for frame-by-frame inspection of combat and physics | `engine/app`, CLI config |
| 072 | Debug flag overlay | F1 overlay lists registered bool debug flags and toggles them at runtime; registry is `engine/debug` with `map[string]*bool`; CLI flags register at startup; overlay sub-package; scene/dialogue updates short-circuit while open | `engine/debug`, `engine/ui/debugoverlay` |
| 073 | Connection platform item | Mirrors player connection state: collidable connected, intangible disconnected, lethal only on reconnect; kills with `SetNewStateFatal` to bypass invulnerability; polls player state; code manages collidability, not JSON alone | game items, disconnect skill |
| 074 | Elevator endpoint item | Mirrors connection state, plays open/close sequence, completes scene; reuses connection enums; `OnTouch` trigger column; absolute `ColorScale` fade; latches trigger and completion once | game items |
| 075 | Pointer input context | `pointer.Source` in `engine/input/pointer`; LIFO `SetSource`/`RestoreSource`; swappable function vars test `MouseSource`; unknown button defaults to left; package-local interface, not a contract | `engine/input/pointer` |
| 076 | Drag-drop controller | `Draggable`/`DropZone` interfaces local to `engine/ui/drag`; register appends to front (highest index = topmost); press tick also sends `OnDrag`; release checked before press; unregister clears state with no callbacks; nil source resolves `pointer.Current()`; `Option` pattern | `engine/ui/drag` |
| 077 | UI button widget | `engine/ui/button` with Idle/Hover/Pressed/Disabled; arming clears when pointer leaves; release precedence; `enabled` defaults true in `New`; `OnClick` fires once per valid press-release; headless Draw with default colors; padding reserved for game-layer text wrapper | `engine/ui/button` |

---

## Do Not Repeat (Gotchas)

- **No engine key literals.** Use `PlayerCommands`; let the game bind keys (`014`).
- **No weapon lifecycle in `Update`.** Actor states own fire, hitbox, and VFX (`042`).
- **No concrete game types in engine.** Add a contract and move the concrete type
  to `kit` when needed (`052`).
- **No `_ = variable` in production code.** Use blank parameter names
  (`func (t *T) Method(_ Type) {}`).
- **Optional JSON numbers use pointers.** `x_flipped: 0` must differ from unset (`070`).
- **Zero-size rect means absent.** Do not invent a "skip axis" rule for
  `footprint_rect` (`064`).
- **Collision state is cleared in code.** `RefreshCollisions` does nothing for a
  state with no `collision_rect` entry, so stale rects can stay (`073`).
- **Do not kill through invulnerability with `Hurt`.** Use `SetNewStateFatal`
  when a hazard must always win (`073`).
- **Do not use relative alpha for a persistent fade.** `UpdateImageOptions`
  does not reset `ColorScale`; use absolute `Reset` + `Scale` (`074`).
- **Do not trust `IsAnimationFinished` to fire once.** Latch it with a bool (`074`).
- **Drag order is inverted on purpose.** Higher index is visually on top; pick
  from the end of the slice (`076`).
- **Release wins over press.** Pointer widgets check release before press to
  avoid stuck state (`076`, `077`).
- **Known open bug from `057`:** `TopDownMovementModel` speed calculation is
  missing `*int64(vx16)` on the X term. It was left unfixed then; check current
  code before relying on it.
- **`PROGRESS.md` logs are historical only.** Several old folders contain
  phase reports, certificates, and dated logs that violate the current
  checklist-only rule in `.agents/WORKFLOW.md`. Do not copy that format.

---

## Reusable Inventory (Present Because of These Stories)

- **Engine:** `contracts/` (actors, body, combat, dialogue, projectile, scene,
  sequences, vfx, tilemaplayer), `entity/actors` + `builder`, `input` +
  `input/pointer`, `physics/body|space|movement|tween`, `skill` contracts,
  `debug`, `ui/button`, `ui/drag`, `ui/debugoverlay`, `ui/hud|menu|speech`
  primitives, `render/particles|vfx`, `data/schemas|config|i18n`, `scene`,
  `sequences`, `utils/fp16`.
- **Kit:** `states`, `skills`, `actors/platformer`, `actors/beatemup`,
  `actors/builder`, `combat/inventory|weapon|melee|projectile`,
  `ui/speech`, `scenes/phases/platformer`, `scenes/phases/beatemup`,
  `scenes/phases/pausemenu`, `render/shadow`.
- **Sample game wiring:** `internal/game/scenes/phases/platformer` and
  `beatemup` remain as regression fixtures and composition examples.
- **Data formats:** skills config JSON, actor sprite JSON with
  `hitbox_frames`, `render_offset`, `footprint_rect`, `x_flipped`, and
  combat particle presets in `assets/particles/vfx.json`.
- **Tooling:** layer dependency guard test, coverage scripts, HTML report
  generator, slow-motion and debug overlays.

---

## Pointers

- `docs/adr/ADR-001` … `ADR-010` — full reasoning for the architecture rules.
- `.agents/ARCHITECTURE_MAP.md` — current package map (includes later work).
- `.agents/constitution.md` — non-negotiable standards and ubiquitous language.
- `.agents/WORKFLOW.md` — current story pipeline and file format.
- Original story folders `001-*` … `077-*` — kept in the Firefly repo archive only (removed from game projects).
