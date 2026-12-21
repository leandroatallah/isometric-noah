---
name: deterministic-testing
description: Pointer to deterministic and fast test rules in .agents/TESTING.md.
---

# Deterministic Testing

See [`.agents/TESTING.md`](../../TESTING.md) §8 Determinism and `.agents/constitution.md` §Tests.

No `time.Sleep`. No real clocks or unseeded randomness. Drive physics and state-machine tests with frame counters or virtual time.
