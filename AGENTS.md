# Agent Guidelines

**Scope:** Coverage priorities, game invariants, code style, story management
scripts. Testing patterns → `.agents/TESTING.md`. Pipeline stages →
`.agents/WORKFLOW.md`. Standards → `.agents/constitution.md`. Design →
`docs/GDD.md`.

## 🎯 Goal

Achieve **80%+ test coverage** across the codebase, prioritizing the isometric
rendering/movement path and the Noah gameplay systems as they are built. The
project follows a three-layer architecture (`engine`, `kit`, `game`): game may
import engine and kit; kit may import engine; engine must not import kit or game.

## 🎮 Gameplay Invariants

These rules apply to every feature, spec, test, and review:

1. **Physics runs in world space.** Isometric projection is for rendering and
   pointer hit-testing only. See
   [ADR-010](docs/adr/ADR-010-isometric-projection.md).
2. **Depth order is `worldX + worldY`.** Use `draworder.SortByIsoDepth`; do not
   invent per-scene sorting rules.
3. **Tile geometry is data.** Read `IsoConfig` from the map/demo wiring; never
   hardcode `64` / `32` in game or engine packages.
4. **Positions are fp16.** Convert with `fp16.From16` / `fp16.To16` before
   projecting or comparing. Never cast floats into gameplay state.
5. **Taming is not a Game Over.** A failed approach knocks Noah back and resets
   the animal to its puzzle sector. Do not add death/restart screens for tame
   failures.
6. **The dog is the default companion.** Delivering a tamed animal to the Ark
   must restore the dog as the active companion.
7. **Resource nodes clear paths.** Harvesting a Tiled resource node grants the
   material and removes the obstacle in one atomic interaction.
8. **Tiled is the level source.** Spawn points, resources, obstacles, and puzzle
   markers come from Tiled maps, not hardcoded coordinates.

## 🔝 Priorities

1. **Isometric transform (`internal/kit/isometric`)**: 87.5% coverage.
   `WorldToScreen`, `ScreenToWorld`, `IsoDepth`, and tile projection. Projection
   changes require round-trip and quantization tests.
2. **Isometric actor (`internal/kit/actors/isometric`)**: 80.0% coverage.
   `IsoCharacter` movement, projected screen position, speed/factor handling.
3. **Isometric movement (`internal/kit/skills`)**: 92.4% package coverage.
   `IsoMovementSkill` axis remapping, diagonal movement, speed factor, blocked
   input.
4. **Isometric scene (`internal/kit/scenes/phases/isometric`)**: 92.0% coverage.
   Draw order, camera follow, shadow projection, tilemap projection install.
5. **Game wiring (`internal/game/scenes/phases/isometric`)**: 0.0% coverage.
   Thin player factory and map wiring; add seams for testing rather than
   Ebiten-dependent tests.
6. **Actor state machine (`internal/engine/entity/actors`)**: 69.0% coverage.
   `handleState`, `StateContributor` (ADR-008), animation transitions — the base
   for Noah, animals, companions, and mounts.
7. **Scene lifecycle (`internal/engine/scene`)**: 72.1% coverage. Transitions,
   tilemap initialization, freeze frame.
8. **Sequences (`internal/engine/sequences`)**: 86.4% coverage. Cutscenes,
   tutorial beats, delivery/return sequences.
9. **Physics skills (`internal/engine/physics/skill`)**: 79.5% coverage. Jump,
   dash, and future companion skills.
10. **Planned Noah systems**: resources/harvesting, animal behaviour and taming,
    Ark construction, companion/mount return. Every new package ships with tests
    from its first story.

## 🛠 Testing Strategy & Patterns

See **[`.agents/TESTING.md`](.agents/TESTING.md)** for all patterns and examples
(table-driven tests, mocking, physics/fp16, isometric projection, scene
lifecycle, headless Ebitengine, i18n).

## 📋 Feature Implementation Workflow

See **[`.agents/WORKFLOW.md`](.agents/WORKFLOW.md)** for the complete
Spec-Driven Development (SDD) pipeline: Story Architect → Spec Engineer → Mock
Generator → TDD Specialist → Feature Implementer → Gatekeeper. The Spec Engineer
produces `SPEC.md` (agent-optimized, token-efficient) and `NOTES.md` (human
context: risks, rationale, playtest steps).

## 📋 Standard Workflow for Coverage Tasks

1. **Check Dashboard**: Run `bash scripts/story.sh` to see what is currently in
   progress across all worktrees.
2. **Analyze Coverage**: Use the coverage tools to identify gaps.
3. **Progress**: Mark `[/]` in `PROGRESS.md` when starting; `[x]` when done.
4. **Identify Gaps**: Read the source file and identify functions or branches
   with 0% coverage.
5. **Create Test File**: If it doesn't exist, create `[filename]_test.go`.
6. **Write Tests**: Follow the patterns in this document and the referenced
   skills. Test both happy paths and error/edge cases.
7. **Verify**: Run the test and check the new coverage percentage.

## ⚠️ Precautions

- **AI Agent Skills**: Skills are located in `.claude/skills/`, `.kiro/skills/`,
  `.qwen/skills/`, and `.opencode/skills/` and synced from `.agents/skills/`.
  Modify source files in `.agents/skills/` and run `make sync-skills` or
  `bash scripts/sync-skills.sh` to update.
- **AI Agent Prompts**: Agent prompts are located in `.opencode/agents/` and
  synced from `.agents/agents/` via `bash scripts/sync-agents.sh`.
- **Never commit changes**. Do not use `git commit` or attempt to stage/commit
  files. The user is responsible for all version control operations.
- **No AI attribution trailers**. Do not add `Co-Authored-By` or similar
  trailers to commit messages.
- **Do not modify production code** unless you find a bug that makes it
  untestable (e.g., global state that needs to be injected).
- **Keep tests fast**. Avoid long `time.Sleep` calls; use virtual time or frame
  counters.
- **No Flaky Tests**. Ensure tests are deterministic.
- **No `_ = variable` Pattern**. Do not use `_ = variable` to silence unused
  variable warnings. Use blank identifier in parameter lists instead:
  `func (t *T) Method(_ Type) {}`

## Code Style: Avoid `_ = variable` Pattern

**Do NOT do this in production code:**

```go
func (t *Transition) Update() {
    _ = t.active  // Bad: clutters code
}
```

**Do this instead:**

```go
func (t *Transition) Update() {}  // Clean: just remove unused field reference
// or
func (t *Transition) Draw(_ *ebiten.Image) {}  // Use blank in param list
```

**Acceptable in tests:** Using `_ = funcCall()` to verify a function doesn't
panic without checking return value.

## 🔍 Key Packages to Target

| Package | Current coverage | Focus area |
|---|---|---|
| `kit/isometric` | 87.5% | World/screen transforms, depth key, quantization edges |
| `kit/actors/isometric` | 80.0% | Player movement, projected position, speed factor |
| `kit/scenes/phases/isometric` | 92.0% | Sort order, camera follow, shadows, tilemap projection |
| `kit/skills` | 92.4% | `IsoMovementSkill` remap/diagonals/blocked input |
| `game/scenes/phases/isometric` | 0.0% | Player factory wiring and map config |
| `engine/entity/actors` | 69.0% | `handleState`, `StateContributor`, animation logic |
| `engine/scene` | 72.1% | Scene transitions, tilemap init, freeze frame |
| `engine/sequences` | 86.4% | Command execution, blocking/interruptible sequences |
| `engine/physics/skill` | 79.5% | Jump, dash, and companion-skill primitives |
| `engine/entity/items` | 51.7% | Resource nodes, triggers, collectibles |

Coverage is a snapshot; run `go test -cover ./...` before changing priorities.

## 🛠 Story Management Scripts

For **what to work on next** and cross-story dependencies, read the active
epic's ROADMAP — see [`.agents/work/ROADMAP.md`](.agents/work/ROADMAP.md) for the
epic index. Story IDs do not imply execution order. For lasting decisions and
lessons from Firefly-era stories `001`–`077`, read
[`.agents/work/HISTORY.md`](.agents/work/HISTORY.md).

Use these scripts to manage story lifecycle. Do **not** move folders manually.

| Script | Purpose |
|---|---|
| `bash scripts/story.sh new <id-slug>` | Create a new story in `backlog/` |
| `bash scripts/story.sh start <id-slug>` | Move story `backlog/` → `active/` (Spec Engineer) |
| `bash scripts/story.sh done <id-slug>` | Move story `active/` → `done/` (Gatekeeper) |
| `bash scripts/story.sh status` | List all stories by lane |
| `go run scripts/next-id.go` | Print the next available story ID |
| `go run scripts/kanban.go` | Generate `kanban.html` board |
