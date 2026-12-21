---
name: go-testing
description: Pointer to table-driven tests and coverage guidance in .agents/TESTING.md.
---

# Go Testing

See [`.agents/TESTING.md`](../../TESTING.md) §1 Table-Driven Tests and §9 Coverage Priorities.

Use `go test -coverprofile=coverage.out` and `go tool cover -func=coverage.out`. Prioritize changed packages and packages below the 80% goal.
