---
name: fixed-point-physics
description: Pointer to fixed-point and collision test guidance in .agents/TESTING.md.
---

# Fixed-Point Physics

See [`.agents/TESTING.md`](../../TESTING.md) §3 Physics & Fixed-Point Arithmetic and [ADR-007](../../../docs/adr/ADR-007-fp16-scale-factor.md).

Validate positions with `fp16.From16` / `fp16.To16`. Cover one pixel before collision, partial overlap, full overlap, multiple collidables, and fast movement over thin walls.
