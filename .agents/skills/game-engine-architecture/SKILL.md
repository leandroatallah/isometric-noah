---
name: game-engine-architecture
description: Pointer to scene, actor-state, and headless test guidance in .agents/TESTING.md.
---

# Game Engine Architecture

See [`.agents/TESTING.md`](../../TESTING.md) §5 Scene Lifecycle and §6 Headless Ebitengine.

Scene order: `OnStart() → Update() → Draw() → OnFinish()`. Test `NavigateTo` / `NavigateBack` with a mock `SceneManager`. Use `ebiten.NewImage`; never `ebiten.RunGame` in unit tests.
