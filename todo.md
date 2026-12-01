# flexgo — TODO

Snapshot of outstanding work.

## Suggested order of work

Reviewed against main `36fafa0a4f16e651fb3b9a03415e9e90f88e8920`
on 1 December 2026. The [README](README.md#installation) separates the
v0.1.2 install from main-only examples and APIs. The
[responsive example](docs/responsive.md) demonstrates an app-owned resize
policy; it does not make that policy part of the library.

| Order | Small next task | Acceptance and stop rule |
| --- | --- | --- |
| 1 | Qualify the [Foundry-generated Go record browser](https://github.com/spik3r/clanker-foundry/blob/21419d57323f04f64b95fb9b9ef587032cf8b1a9/modeling/tui/RESPONSIVE-INTEGRATION.md) against exact Flexgo main before proposing a new API or tag. In a disposable downstream host, generate the same package once, then run its existing cases using the documented v0.1.2 pin and a candidate checkout with only the Flexgo replacement changed. | Record both source revisions, Go version, resolved module graphs and model/manifest identities. Compare the same width/height boundaries, visible selection, narrow hints, wide → compact → tiny → wide transitions and ANSI/wide text using synthetic records. Preserve the host's offset-clamping contract; do not substitute the reference demo's scroll-intent policy. If dependencies cannot stay comparable or there is no usable baseline, record the reason rather than updating pins. No downstream change or tag. |
| 2 | If that comparison finds a mismatch, reduce it to one regression and identify which layer owns it. | Fail against the affected revision, then pass with the smallest fix. Library work covers allocation or leaf rendering; generated code, selected IDs, focus, loading/error and scroll policy stay with the consumer. Changes in a consumer require a separate claim. If there is no mismatch, record compatibility rather than adding a helper. |
| 3 | If an actual consumer needs a main-only API or fix, prepare a no-tag release rehearsal. | Check the tagged Quick Start and candidate source examples independently, then run the supported minimum-Go CI checks and document the additive or breaking changes. Keep the distinction between staged and published module versions. Do not tag or move any consumer pin until separately approved. |

Use the [existing render baseline](docs/benchmarks.md) only if a confirmed
layout fix warrants a performance comparison. Keep the design backlog below
deferred until a consumer requirement shows that callbacks and current recipes
cannot express the needed behaviour. This plan reserves no implementation.

Legend: 🐞 bug · 🧪 test gap · 🧹 polish · 🎨 feature · 🏛️ architectural

---

## Deferred architecture choices

### X1. 🏛️ Two-phase layout (measure → arrange → paint)

Splitting `Render` into `Layout(w,h) → laidOut` + `Paint() → string`
unlocks X2 (Wrap), X3 (natural-size `View`), layout caching, and a
fuller `Inspect(root)` that shows actual laid-out sizes. Significant
refactor — defer until one of its dependants becomes necessary.

### X2. 🏛️ `Wrap` support

CSS `flex-wrap: wrap`. Needs X1.

### X3. 🏛️ Richer `View` signature

Current `func(w, h int) string` has no way to say "I only need 3
rows." A `Measure(w, h) (int, int)` interface would let `distribute`
honour natural sizes. Needs X1.

### X4. 🏛️ `FlexGrow` / `FlexShrink` / `FlexBasis`

Single `Flex` conflates grow with basis and has no separate shrink factor.
The current no-shrink behavior for fixed sizes and minima is documented in
the README; overconstrained layouts may exceed the available area. A separate
grow/shrink/basis model remains a design choice to make when needed.

---

## Possible features

- 🎨 **`flexgo.Place()`** — absolute positioning (tooltips, floating
  panels), port of lipgloss `Place`.
- 🎨 **`Overflow`** — `OverflowClip` / `OverflowEllipsis` for text
  that exceeds its box. `ClipView` now offers opt-in clipping for leaf callbacks;
  node-level overflow policy remains a separate design choice.
- 🎨 **Percentage sizes** — `Width: "50%"` alt to flex. Requires
  parsing; maybe overkill.
- 🎨 **Theme** — named colours a recipe references; palettes
  swappable without rewriting recipes. The `demo/scanner/widgets.go`
  palette block is a working sketch of what this would look like.

Each of these warrants its own design discussion before coding.

---

## Examples and infrastructure

- ✅ **`example/bubble_components`** — [Bubbles integration](example/bubble_components/README.md)
  with bounded leaf views, focus routing, cursor/scroll retention and resize tests.
  Interactive terminal fidelity remains qualified by the guide's renderer limitation.
- ✅ **`example/responsive`** — [responsive master/detail reference](docs/responsive.md)
  with state-preserving breakpoints, bounded leaf output and navigation tests.
- 🧪 **Benchmark suite** — the [Render baseline](docs/benchmarks.md) is in
  place for comparison before X1; it does not set a timing threshold.

---

## Reference app

`demo/scanner/` is a larger skeleton showing how to structure an app
with multiple screens, tabs, scrollable panels, a modal, and a
centralised keymap. Its `README.md` is the architectural tour — copy
the patterns (root-model routing, one-way screen data flow, central
`KeyMap`, viewport state living on the screen, `centered` helper for
fixed-size cards) when building apps on flexgo.

---

## Recipe deliverables checklist

Standing checklist for any new `flexgo/layouts/*` recipe added:

- Recipe function returning `*flexgo.Node`, all dimensions/styles
  overridable on the returned node.
- Doc comment with a `// Customize (top 3 overrides):` block.
- `example/layouts/<recipe>/main.go` with BubbleTea wrapping.
- `example/builder/layouts/<recipe>/main.go` with the equivalent
  built via `NodeBuilder`.
- Golden file via `golden_test.go` registration.
