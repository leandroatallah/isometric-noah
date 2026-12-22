# NOTES — 089-ark-construction

## Design Choices

- **Ark is its own package `internal/game/ark`** holding progress model and
  site entity. `world.Session` only stores the progress pointer, so stage state
  survives phase swaps without engine/kit importing game packages.
- **Deposits are atomic full-stage costs.** `E` consumes the entire next stage
  cost (default stages: `3 wood`, then `2 wood + 1 stone`) or nothing. No
  partial-deposit ledger, no cooldown, no double-charge: the cost check and
  debit share one `Progress` lock, and `Materials.Spend` validates both
  resources before deducting either.
- **Stage data lives in `ark.DefaultStages()`**, not Tiled properties. Tiled is
  the level source for the Ark placement marker and resource/spawn geometry;
  construction costs are game rules exercised by tests. The active stage is
  still derived from `Progress` only.
- **Locked exits remain interactable targets.** `CanInteract` stays range-only
  so the prompt/outline shows `locked_prompt`; `Interact` returns before
  routing. This gives visible feedback instead of a silent no-op exit. Unlock
  is evaluated live via closure, so returning to the hub after completion works
  without rebuilding the map.
- **Forest is the first animal sector placeholder.** The hub's existing forest
  exit is gated; `090` fills the forest map with the taming puzzle. Return exits
  and forest→hub travel stay always open.
- **Ark HUD is always visible** (top-right, beside resource counts) so the
  player sees required materials before walking back to the Ark. Site placeholder
  image size/color changes per completed stage.

## Risks

- **Existing 093 test must change intentionally:** hub scene test that presses
  `E` on the forest exit with a fresh session expects a route; after AC-9 it
  must complete Ark progress first (and should assert the locked no-route path).
- `tilemap.Property.Value` is a Go `string`; author `requires_ark_complete` as
  a Tiled **string** property `"true"`. JSON bool values break unmarshal.
- Interact range uses `IsoConfig` margins; Ark landmark is non-obstructive, so
  gameplay must not assume blocking collision from the placeholder.
- Ark progress defaults to two stages; `091` animal delivery can add either a
  separate post-unlock visual stage or extend `Progress` without changing the
  gated-exit closure contract.
- Ark-site map currently 8×8; placing the Ark landmark `x=768,y=256` keeps it
  clear of `PlayerStart`/`from_hub`/`HubExit` while remaining reachable.
- `Materials.Spend` must never allow negative counters; keep lock order
  Progress → Materials to avoid deadlock.

## Future

- Final Ark art and stage sprites replacing placeholder generated images.
- Sound/VFX feedback for deposit, stage completion, and unlock.
- Stone-heavy or multi-resource stage progression and Ark upgrade tiers.
- Animal housing/delivery (`091`) advancing the Ark visual after region unlock.
- Dedicated animal-sector phase/map if forest outgrows the placeholder role.

## Playtest

**Standalone:** Yes — run `go run main.go --skip-intro` (or choose **Isometric
Farm**). In the hub, check the forest exit prompt says it needs the Ark complete
and pressing `E` does not travel. Harvest wood/stone; nodes prompt
`Wood/Stone is enough for the Ark` once that resource reaches the remaining
requirement. Travel to the Ark Site, walk to the incomplete Ark sprite and press
`E` to deposit whatever you carry (partial deposits allowed) toward the single
`6 wood, 3 stone` requirement. The Ark HUD shows deposited/required amounts.
When complete, a black screen holds for about three seconds and returns to a
fresh Ark-site scene with the larger completed Ark sprite. Return to the hub and
confirm the forest exit now reads `Go to Forest` and fades to the forest map.
The original staged-playtest notes above are historical; the Post-Done Follow-Up
section describes the current behavior.


## Post-Done Follow-Up

The initial staged full-cost implementation was superseded during follow-up
playtesting:

- Ark progress is one flat requirement (`6 wood, 3 stone`), not stages.
- Deposits are partial; carried material pays down the remainder over multiple
  visits, and `Materials` caps collection at the remaining requirement.
- Tree/rock prompts report `Wood/Stone is enough for the Ark` and block further
  collection once that resource is capped.
- The placeholder colored rectangle was replaced by sprite states in
  `assets/entities/objects/ark.json` (`ark-incomplete.png` / `ark-complete.png`).
- Full completion triggers a 3-second black-screen transition and returns to a
  fresh Ark-site scene with the larger completed sprite.
- Tree chopping returns from `Chopping` to `Idle` when the chop animation ends,
  fixing the infinite shake loop.
