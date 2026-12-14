# Feature Plan: Card UI — Drag & Drop + Interactive Widgets

**Request:** Drag-and-drop mechanic for card-game interactions (LoR / Slay the Spire style) plus reusable interactive UI widgets (buttons, menus).
**Done Gate:** Story `078-card-game-demo-scene` — minimal playable card scene with Hand, Board drop zone, and a clickable button.
**Epic:** `card-ui` (deferred sample; unrelated to the active `isometric-noah` epic).

## Context

Engine input layer is keyboard-only today; pointer (mouse) is a foundational gap. All four stories build on it.

## Decisions (resolved)

- **Layers:** pointer-input → `internal/engine/input/pointer`; DragController + Draggable + DropZone → `internal/engine/ui/drag`; Button → `internal/engine/ui/button`; card demo scene → `internal/game/scenes/cards`.
- **Coordinates:** screen-pixel `int` everywhere; fp16 (physics-only) does NOT apply to UI.
- **Pointer:** mouse-only in Story 075. Touch is additive later — out of scope.
- **Hit-test:** rect bounds via `image.Rectangle`. No alpha-image pixel hit-test.
- **Game variants:** composition over inheritance. Engine `Button` carries generic state + styled config fields (bg color, border, padding, font, icon). Game wraps `*ui.Button` and feeds a style preset or per-instance config. Theme = data, not engine fork.

## Story Map

| # | Slug | Depends on | Playable after? |
|---|------|------------|-----------------|
| 075 | pointer-input-context | — | ✅ done — input foundation only; no visible behaviour |
| 076 | drag-drop-controller | 075 | Unblocked — drag engine works but no card data or scene |
| 077 | ui-button-widget | 075 | Unblocked — button clickable in isolation, no game scene |
| 078 | card-game-demo-scene | 076, 077 | **Yes** — drag cards from Hand onto Board zone; click button to draw/end turn |

## Story Notes

- **075 pointer-input-context:** ✅ DONE (2026-07-06). `input/pointer` package. `Source` interface (Position (int,int), IsButtonPressed / IsButtonJustPressed / IsButtonJustReleased per `Button` enum), stateless `MouseSource`, swappable function vars for tests (mirrors existing `input.isKeyPressed` pattern), `Current`/`SetSource`/`RestoreSource` LIFO stack. 100% coverage. No ebiten.RunGame in unit tests. Clarified: `inpututil` is sub-pkg of `ebiten/v2` (no go.mod change).
- **076 drag-drop-controller:** `ui/drag` package. `Draggable` interface (Bounds, OnDragStart / OnDrag / OnDrop), `DropZone` interface (Bounds, Accepts(Draggable) bool, OnDropZoneEnter / OnDropZone / OnDropZoneExit), `DragController` wires Source → active Draggable → hovered DropZone. Z-order front-to-back via slice index. Rect hit-test only.
- **077 ui-button-widget:** `ui/button` package. State machine: Idle / Hover / Pressed / Disabled. `Button` struct holds target Rectangle + style config + OnClick callback. Pointer-driven via `input/pointer.Source`. Optionally retrofit existing `ui/menu` to accept pointer clicks (secondary; call out in AC if in scope).
- **078 card-game-demo-scene:** `game/scenes/cards` — `Card` (cost / art rectangle / health), `Hand` (fan-out layout), `Board` (grid drop zone). Drag Card from Hand → Board drop zone. Button (End Turn) clears board or reshuffles hand. Minimal: no deck, no mana pay, no combat — only the drag-into-zone + click flow.