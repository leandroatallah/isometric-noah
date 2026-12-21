---
name: mocking-strategies
description: Pointer to mock placement and boundary rules in .agents/TESTING.md.
---

# Mocking Strategies

See [`.agents/TESTING.md`](../../TESTING.md) §2 Mocking.

Mock only at system boundaries using `internal/engine/contracts/`. Shared mocks live in `internal/engine/mocks/`; package-local mocks live in `mocks_test.go`.
