# SPEC — 089-ark-construction

## 1. Materials & Ark model [AC-2, AC-3]

`internal/game/entity/items/materials.go`:

```go
func (m *Materials) Spend(wood, stone int) bool
```

- `m == nil || wood < 0 || stone < 0` → `false`, no mutation.
- Under `m.mu`: if `wood > m.wood || stone > m.stone` → `false`, no mutation.
- Else deduct both and return `true`. `AddWood`/`AddStone` unchanged.

`internal/game/ark/progress.go`:

```go
type MaterialCost struct { Wood, Stone int }
type Stage struct { Cost MaterialCost }
func DefaultStages() []Stage // [{Wood:3}, {Wood:2, Stone:1}]
func FormatCost(c MaterialCost) string // "2 wood, 1 stone" / "3 wood" / "" for zero

type Progress struct { /* mu sync.Mutex; stages []Stage; completed int */ }
func NewProgress(stages []Stage) *Progress // copies; clamps negative costs to 0
func (p *Progress) Completed() int
func (p *Progress) Total() int
func (p *Progress) Complete() bool // completed >= len(stages); empty == complete
func (p *Progress) NextCost() (MaterialCost, bool) // false when complete
func (p *Progress) Deposit(materials *gameitems.Materials) (deposited bool, completed int)
```

- `Deposit`: lock `Progress`; if complete or `materials == nil` or
  `!materials.Spend(cost.Wood, cost.Stone)` → `(false, completed)`; else
  `completed++`, return `(true, completed)`. Lock order is always Progress →
  Materials.

## 2. Session & gated exit [AC-1, AC-8, AC-9]

`internal/game/world/session.go`:

```go
type Session struct {
    Materials *gameitems.Materials
    Ark       *ark.Progress
    // existing private fields unchanged
}
func NewSession() *Session // Ark = ark.NewProgress(ark.DefaultStages())
func (s *Session) ArkProgress() *ark.Progress // nil-safe
```

- `NewSession` keeps empty materials, hub location, dog slot; Ark starts at 0.
- Ark progress is the same pointer across scene/location swaps.
- `NewIsometricPhaseSceneWithSession` initializes `session.Ark` with
  `DefaultStages()` when nil (mirrors the Materials nil guard).

`internal/game/world/exit.go`:

```go
func NewExit(spec tilemap.ExitPoint, cfg isometrickit.IsoConfig, onRoute func(ExitRoute) error) *Exit // open
func NewGatedExit(spec tilemap.ExitPoint, cfg isometrickit.IsoConfig, onRoute func(ExitRoute) error, isOpen func() bool) *Exit
func (e *Exit) Locked() bool // isOpen != nil && !isOpen()
```

- `Locked()` evaluates the callback live (unlocks without rebuilding scene).
- `CanInteract(player)` stays range-only so the locked target still highlights.
- `InteractionPrompt()`: when locked → `spec.LockedPrompt` or
  `"Complete the Ark first"`; when open → existing authored/fallback prompt.
- `Interact(player)`: range check; if `Locked()` → return before callback (no
  log, route, fade, or mutation). Otherwise existing route behavior.

## 3. Tiled parser [AC-4, AC-8]

`internal/engine/render/tilemap/map_data.go`:

```go
type ExitPoint struct {
    ID, TargetLocation, TargetSpawn, Prompt string
    LockedPrompt string
    RequiresArkComplete bool
    X, Y int
}
type LandmarkPoint struct {
    ID, Type string
    X, Y, Width, Height int
    Properties map[string]string
}
```

- `GetExits`: `LockedPrompt = objectProperty(obj, "locked_prompt")`;
  `RequiresArkComplete = parseBoolProp(objectProperty(obj, "requires_ark_complete"))`
  where true is trimmed `"true"` (case-insensitive) or `"1"`.
- `GetLandmarks`: populate `Properties` with all `obj.Properties` name→value.
- Existing ID/type/coordinate parsing unchanged.

## 4. Ark site entity [AC-5, AC-6, AC-7]

`internal/game/ark/site.go`: `Site` implements `isometricphasescene.Interactable`
plus drawable (`Image`, `ImageOptions`, `UpdateImageOptions`).

```go
func NewSite(
    lm tilemap.LandmarkPoint,
    cfg isometrickit.IsoConfig,
    progress *Progress,
    materials *gameitems.Materials,
) *Site
func (s *Site) CanInteract(player body.Collidable) bool
func (s *Site) Interact(player body.Collidable)
func (s *Site) InteractionPrompt() string
func (s *Site) VisualStage() int
func (s *Site) Image() *ebiten.Image
func (s *Site) ImageOptions() *ebiten.DrawImageOptions
func (s *Site) UpdateImageOptions()
```

- Nil progress → `NewProgress(DefaultStages())`; nil materials → `NewMaterials()`.
- Footprint: landmark rect (`max(Width,1) x max(Height,1)` at `lm.X,lm.Y`),
  non-obstructive, ID `lm.ID` (fallback `"ark"`).
- Interact margin follows Exit: `cfg.TileH/4`, fallback `cfg.TileW/8`, else 8.
- `CanInteract`: false when complete, nil player, or out of range.
- `InteractionPrompt`: complete → `""`; else `"Deposit " + FormatCost(next)`.
- `Interact`: if `CanInteract`, `ok, _ := progress.Deposit(materials)`; on `ok`
  rebuild placeholder visual and set `visualStage = progress.Completed()`.
- Visual: generated placeholder image per stage (size/color vary with stage);
  `UpdateImageOptions` anchors bottom-center over body rect (same pattern as
  house landmark). `VisualStage()` returns last rendered stage.

## 5. Scene wiring & HUD [AC-5, AC-7, AC-9, AC-10]

`internal/game/scenes/phases/isometric/scene.go`:

- Landmark loop switch:
  - `lm.Type == "house"` → existing placeholder body.
  - `lm.Type == "ark"` → `ark.NewSite(lm, IsoConfig, session.Ark, session.Materials)`,
    add to `PhysicsSpace` only (not ActorManager, no dog coupling).
- Exit loop: if `spec.RequiresArkComplete` use
  `world.NewGatedExit(spec, IsoConfig, router.Travel, func() bool { p := session.ArkProgress(); return p != nil && p.Complete() })`;
  otherwise existing `world.NewExit`.
- `NewIsometricPhaseSceneWithSession`: guard `session.Ark == nil`, create
  `arkHUD := gamehud.NewArkHUD(session.Ark, ctx.Font)`, draw in `DrawOverlay`
  after `resourceHUD` (top-right, no overlap with top-left resources HUD).

`internal/game/ui/hud/ark.go`:

```go
type ArkStatus interface {
    Completed() int
    Total() int
    NextCost() (ark.MaterialCost, bool)
}
type ArkHUD struct { /* status, font */ }
func NewArkHUD(status ArkStatus, font *font.FontText) *ArkHUD
func (h *ArkHUD) Draw(screen *ebiten.Image)
```

- Text: incomplete → `"Ark: 1/2  Next: 2 wood, 1 stone"`; complete →
  `"Ark: 2/2  Complete"`; nil/zero total → `"Ark: 0/0"`.
- Nil `screen` no-op; nil font draws background only (matches ResourcesHUD).

## 6. Map authoring [AC-4, AC-8, AC-9]

- `assets/tilemap/noah-ark-site/noah-ark-site.tmj`: add `Landmarks` object layer
  with object name `Ark`, type `ark`, raw rect `x=768,y=256,width=256,height=256`
  (world rect `X=1536,Y=256,W=512,H=256`), string properties
  `body_id=ark`, `landmark_type=ark`. Spawn/exit objects unchanged.
- `assets/tilemap/kenney-isometric-farm/kenney-isometric-farm.tmj`: on
  `ForestExit` add string properties `requires_ark_complete="true"` and
  `locked_prompt="Complete the Ark first"`. Use Tiled string properties
  (`Property.Value` is `string`; JSON bool values fail unmarshal).
- Forest map unchanged; represents first animal sector until `090`.

## 7. Red Phase test matrix (pre / act / post)

| ID | Pre | Act | Post |
|---|---|---|---|
| M1 | wood=2,stone=1 | `Spend(3,0)` | false; 2/1 unchanged |
| M2 | wood=2,stone=1 | `Spend(2,1)` | true; 0/0 |
| M3 | any | `Spend(-1,0)` or nil receiver | false; unchanged |
| P1 | default progress, empty materials | `Deposit` | false; completed 0 |
| P2 | wood=3 | `Deposit` | true; completed 1; wood 0 |
| P3 | completed 1, wood=2,stone=1 | `Deposit` | true; completed 2; 0/0; Complete |
| P4 | complete, materials rich | `Deposit`, `NextCost` | false; ok=false; no mutation |
| S1 | `NewSession` | read `ArkProgress` | nonnil; 0/2; dog/hub defaults |
| T1 | fixture/maps | `GetExits`, `GetLandmarks` | forest exit gated+locked prompt; Ark exit open; ark landmark ID/type/rect/properties |
| E1 | gated exit locked | `Interact` near | no callback; `Locked()` true; locked prompt |
| E2 | same exit, gate flips true | `Interact` near | callback once; authored prompt; `Locked()` false |
| A1 | site near, wood>=cost | `Interact` | stage+1; materials debited; `VisualStage()` changes |
| A2 | incomplete materials / far / nil player | `Interact`, `CanInteract` | stage/materials unchanged; false out of range |
| A3 | complete progress | `CanInteract`, prompt, `Interact` | false; `""`; no-op |
| H1 | progress 1/2; complete; nil | `ArkHUD.text`/`Draw` | expected strings; nil-safe draw |
| W1 | ark-site phase, session | scene `OnStart` | `*ark.Site` body `id=ark`, non-obstructive, drawable+interactable; HUD overlay draws |
| W2 | session stage 0, hub | scene `OnStart`, press E near forest exit | locked: no route; after Ark complete: routes |
| W3 | artefact | re-enter ark-site new scene | same `session.Ark` stage/materials persist |
| R1 | full suite | `go test ./...` | existing platformer/beatemup pass; update 093 hub exit test to complete Ark before forest route |

## Contracts / mocks

No new engine contracts in `internal/engine/contracts/`; gate is a package-local
closure and tests use fake input/router doubles. The Implementer mock step can be skipped.
