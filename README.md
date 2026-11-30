# flexgo

A Go library for building flexible, responsive terminal UIs (TUIs) using a flexbox-inspired layout system. flexgo wraps the [Charm](https://charm.sh/) ecosystem ([BubbleTea](https://github.com/charmbracelet/bubbletea), [Lipgloss](https://github.com/charmbracelet/lipgloss)) and exposes a tree-based layout API modelled after CSS Flexbox.

![flexgo scanner demo](docs/demo-scanner.gif)

A larger reference app built on flexgo — three screens, tabbed scrollable panels, keymap modal, centralised key dispatch. See [`demo/scanner/`](demo/scanner/) for the architectural tour.

## Recipe gallery

| | |
|---|---|
| ![dashboard](docs/layouts-dashboard.gif) | **`layouts.Dashboard`** — sidebar + header + main + status. The htop / k9s / lazygit shape. |
| ![tabs](docs/layouts-tabs.gif) | **`layouts.Tabs`** — tab strip + active panel; the active-tab underline tracks the title via `AlignSelf`. |
| ![form](docs/layouts-form.gif) | **`layouts.Form`** — stacked label / field rows with right-aligned labels. |
| ![modal](docs/layouts-modal.gif) | **`layouts.Modal`** — centred bordered dialog floated via auto-margins. |

> GIFs are generated from [`tapes/`](tapes/) using [vhs](https://github.com/charmbracelet/vhs).

## Responsive screens

Run these demos from a [source checkout](#run-examples-from-source).

The [responsive master/detail example](docs/responsive.md) switches between
side-by-side and single-pane layouts while preserving selection, focus and
scroll state. It includes a tiny-terminal fallback and tested resize/navigation
flows for generated or hand-written TUIs. Run `go run ./example/responsive`.

For peer cards, [`layouts.AutoGrid`](docs/autogrid.md) reflows equal-width slots
from its allocated content width, including inside nested layouts. Run
`go run ./example/layouts/autogrid` or its builder equivalent.

## Tab labels in narrow layouts

`layouts.Tabs` keeps its title/underline strip to two rows. Long labels use an
ellipsis within their allocated column; multiline labels show their first line
with an ellipsis. Truncated multiline labels close their ANSI style and hyperlink
state before neighboring content. ANSI styling and wide Unicode labels use
terminal cell widths. Tabs expand to four spaces before measuring, so labels
containing tabs truncate and underline consistently.
The active panel keeps its allocation as labels grow or the terminal narrows.
Panel callbacks still need to bound their own output.

## Layout diagnostics

Call `flexgo.Validate(root)` before rendering a dynamically assembled tree to
check conflicting fields, invalid bounds, nil children and child-reference
cycles. Joined errors include the path to each problem. `flexgo.Inspect(root)`
prints structural sizes and marks repeated ancestors as `<cycle>` without
recursing into them. Shared acyclic subtrees are allowed and shown at each
occurrence. Fix cycles before calling `Render`; rendering does not validate
the tree automatically.

## Installation

Use Go 1.25.5 or newer. In your own Go module, install the tagged release:

```bash
go get github.com/spik3r/flexgo
```

The Quick Start below works with [v0.1.2](https://github.com/spik3r/flexgo/blob/v0.1.2/README.md).
The responsive demos, `layouts.AutoGrid` and `flexgo.ClipView` shown on this
page are on `main`, not in v0.1.2.

### Run examples from source

```bash
git clone https://github.com/spik3r/flexgo.git
cd flexgo
go run ./example/responsive
```

This runs against the checkout. It does not change the Flexgo version in your
own project.

## Quick Start

```go
package main

import (
	"fmt"

	"charm.land/lipgloss/v2"

	"github.com/spik3r/flexgo"
)

func main() {
	page := flexgo.VBox(
		&flexgo.Node{Height: 3, Justify: flexgo.JustifyCenter, View: box("HEADER")},
		&flexgo.Node{
			Dir:     flexgo.Row,
			Flex:    1,
			Justify: flexgo.JustifySpaceBetween,
			Children: []*flexgo.Node{
				{Flex: 3, View: box("LEFT")},
				{Flex: 7, View: box("RIGHT")},
			},
		},
		&flexgo.Node{Height: 3, Justify: flexgo.JustifyCenter, View: box("FOOTER")},
	)

	out := page.Render(80, 24)
	fmt.Println(out)
}

func box(label string) func(int, int) string {
	return func(w, h int) string {
		return lipgloss.NewStyle().
			Border(lipgloss.NormalBorder()).
			Width(w).Height(h).
			Align(lipgloss.Center, lipgloss.Center).
			Render(label)
	}
}
```

## Core Concepts

### Node

The `Node` is the fundamental building block. Every element in your UI is a `Node`, including leaf nodes (with `View` functions) and container nodes (with `Children`).

### Direction

`Row` lays out children horizontally; `Col` lays out children vertically.

```go
node.Dir = flexgo.Row  // horizontal layout
node.Dir = flexgo.Col   // vertical layout
```

### Sizing

Three ways to size a node:

```go
// Fixed size (takes precedence over flex)
node.Width = 80
node.Height = 24

// Relative share of remaining space along the parent's main axis
node.Flex = 1

// Constraints
node.MinWidth = 10
node.MaxWidth = 100
```

`Render(w, h)` supplies the root's available size; root `Flex` and min/max do
not choose it. Positive root `Width` or `Height` can reduce its inner area after
frame and margin space is reserved. For children of a `Row`, a positive `Width`
takes precedence over `Flex`; for children of a `Col`, a positive `Height` does.
A child without a positive fixed size on that axis uses its `Flex` value as a
relative weight.
`Flex: 0` defaults to weight 1 in this case.

Min/max constraints can adjust child allocations; a child's own fixed sizing
can still reduce the area passed to its `View`. Remaining space is
redistributed among eligible children. Integer division gives leftover cells
to earlier flexible children. If allocations retained after constraints exhaust
the available space, other flexible children receive no additional share. The
allocator does not shrink those sizes merely to fit, and rendering does not
guarantee clipping to the parent's bounds.

### Bound leaf content

Wrap a text callback with `ClipView` when it must fit its allocation:

```go
view := flexgo.ClipView(func(w, h int) string {
    return "A long first line\nA second line\nA third line"
})
node := &flexgo.Node{View: view}
// Builder equivalent: flexgo.NewNode().View(view).Build()
fmt.Println(node.Render(12, 2))
```

`ClipView` keeps the first `h` lines and first `w` terminal cells per line. It
neither wraps nor adds padding or ellipsis. Wide characters and grapheme clusters
stay whole. Tabs become four spaces; CRLF and CR become newlines. SGR styles and
OSC-8 links carry across retained lines and close before adjacent content.
Short plain text and intentional blank lines remain unchanged.

The original callback runs once with its supplied content dimensions, or not at
all when either dimension is nonpositive. A nil callback produces empty output.
The adapter stores no render state; application state still belongs to the caller.
Both [AutoGrid examples](example/layouts/autogrid) and the
[responsive example](example/responsive) use it.

This bounds the callback's text only. Borders, padding, gaps and fixed or minimum
sizes can still exceed the available area. Callbacks containing arbitrary terminal
cursor-control sequences are outside the text geometry guarantee. Existing
callbacks keep their current overflow behavior unless wrapped.

### Justify (Main Axis)

Controls where children are placed along the main axis when there is remaining space:

```go
node.Justify = flexgo.JustifyStart       // children packed to start (default)
node.Justify = flexgo.JustifyCenter      // children centered
node.Justify = flexgo.JustifyEnd         // children packed to end
node.Justify = flexgo.JustifySpaceBetween // space distributed between children
```

With two or more children, `JustifySpaceBetween` uses all spare cells between
children, with leftover cells from integer division assigned to earlier gaps. Gaps differ by at most one cell
when there is spare space; configured `Gap` remains the minimum.

### Align (Cross Axis)

Controls where children sit on the cross axis (vertical for Row containers, horizontal for Col containers):

```go
node.Align = flexgo.AlignStart   // children at top/left (default)
node.Align = flexgo.AlignCenter  // children centered
node.Align = flexgo.AlignEnd     // children at bottom/right
```

### Spacing

**Gap** inserts space between siblings:

```go
node.Gap = 3  // 3 characters of space between children
```

**Padding** creates inner space between a container's edge and its children:

```go
node.Padding = 2  // 2 characters of padding on each side

// Per-side padding
node.Paddings = flexgo.Spacing{Top: 1, Right: 2, Bottom: 1, Left: 2}
```

**Margin** shrinks a node within its allocated slot:

```go
node.Margin = 1  // 1 character of margin on each side

// Per-side margin
node.Margins = flexgo.Spacing{Top: 1, Bottom: 1}
```

### Colors and Borders

Colors are typed as `color.Color` (use `lipgloss.Color(...)` for ANSI/hex values):

```go
node.Background = lipgloss.Color("237")

node.Border = lipgloss.NormalBorder()
node.BorderForeground = lipgloss.Color("240")
node.BorderBackground = lipgloss.Color("237")
```

### Auto Margins

For centering or right-aligning a fixed-width node within its parent:

```go
node.Width = 80
node.MarginLeftAuto = true
node.MarginRightAuto = true // centered

node.MarginLeftAuto = true
node.MarginRightAuto = false // right-aligned
```

`MarginLeftAuto`/`MarginRightAuto` and `MarginTopAuto`/`MarginBottomAuto`
only work when there is spare space in the allocated axis. They are effective
for roots and in containers that do not exact-size children on that axis.

### AlignSelf

Use `AlignSelf` on a child to override the parent container's `Align` setting:

```go
alignEnd := flexgo.AlignEnd
child.AlignSelf = &alignEnd
```

### Debug Mode

Set `Debug: true` to draw a border around the node for layout debugging:

```go
node.Debug = true
```

Set `Name` to include a label in debug borders, and use helpers for whole trees:

```go
node.Name = "sidebar"
flexgo.DebugAll(root)
flexgo.DebugOff(root)
```

### Convenience Constructors

```go
root := flexgo.VBox(
	flexgo.HBox(left, right),
	flexgo.Spacer(1),
	flexgo.Leaf(viewFn),
)
```

## Builder Pattern

flexgo provides a fluent builder API for constructing node trees:

```go
page := flexgo.NewNode().
    Dir(flexgo.Col).
    Flex(1).
    Children(
        flexgo.NewNode().
            Dir(flexgo.Row).
            Height(3).
            Justify(flexgo.JustifyCenter).
            View(headerView),
        flexgo.NewNode().
            Dir(flexgo.Row).
            Flex(1).
            Justify(flexgo.JustifySpaceBetween).
            Children(
                flexgo.NewNode().Flex(3).View(leftView),
                flexgo.NewNode().Flex(7).View(rightView),
            ),
    ).
    Build()
```

## Integration with BubbleTea

With Bubble Tea v2, return a `tea.View` built from flexgo's rendered string:

```go
package main

import (
	"log"

	tea "charm.land/bubbletea/v2"
	"github.com/spik3r/flexgo"
)

type model struct {
	width  int
	height int
	page   *flexgo.Node
	ready  bool
}

func (m model) Init() tea.Cmd { return nil }

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.ready = true
	case tea.KeyPressMsg:
		if msg.String() == "q" || msg.String() == "ctrl+c" {
			return m, tea.Quit
		}
	}
	return m, nil
}

func (m model) View() tea.View {
	if !m.ready {
		return tea.NewView("Loading...")
	}
	return tea.NewView(m.page.Render(m.width, m.height))
}

func main() {
	page := &flexgo.Node{View: func(w, h int) string { return "Hello" }}
	if _, err := tea.NewProgram(model{page: page}).Run(); err != nil {
		log.Fatal(err)
	}
}
```

## Layout Algorithm

The rendering flow:

```
Render(w, h)
  → subtract margin → subtract padding
  → if leaf: call View(w, h)
  → if container: renderChildren()
      → distribute() assigns widths or heights based on Flex
      → each child.Render() called recursively
      → applyAlign() for cross-axis alignment
      → join() for main-axis (Justify) arrangement
  → reapply padding → reapply margin
```

## Examples

Run the examples to see flexgo in action. Full index: `example/README.md`.

```bash
# Static layouts
cd example/basics/basic && go run main.go
cd example/basics/centered && go run main.go
cd example/basics/justify && go run main.go
cd example/basics/align && go run main.go
cd example/basics/spacing && go run main.go

# Builder API
cd example/builder/basic && go run main.go
cd example/builder/alignself && go run main.go

# Dynamic BubbleTea example
cd example/dynamic && go run main.go

# Auto-margin centering
cd example/margins/hautocenter && go run main.go
cd example/margins/vautocenter && go run main.go
cd example/margins/centered_layout && go run main.go

# Recipes (flexgo/layouts)
cd example/layouts/dashboard && go run main.go
cd example/layouts/form && go run main.go
cd example/layouts/grid && go run main.go
cd example/layouts/headerbodyfooter && go run main.go
cd example/layouts/modal && go run main.go
cd example/layouts/splitpane && go run main.go
cd example/layouts/tabs && go run main.go
```

## CSS Flexbox Comparison

| CSS Flexbox      | flexgo           | Description                                    |
|-----------------|------------------|------------------------------------------------|
| `flex-direction` | `Dir`            | `Row` = row, `Col` = column                     |
| `flex`          | `Flex`           | Relative main-axis weight; 0 defaults to 1 without a positive fixed size on that axis |
| `width/height`  | `Width/Height`   | Fixed dimensions                               |
| `justify-content` | `Justify`       | Main axis alignment                            |
| `align-items`    | `Align`          | Cross axis alignment                           |
| `gap`           | `Gap`            | Space between children                         |
| `padding`       | `Padding`        | Inner spacing                                  |
| `margin`        | `Margin`         | Outer spacing                                  |
| `margin-auto`    | `MarginLeftAuto`  | Horizontal centering/alignment                 |

## Testing

```bash
go test ./...

# Regenerate example golden snapshots
go test -run TestExampleGolden -update
```

## Concurrency

`Render` is safe to call concurrently on the same node tree. Mutating node
fields is not safe concurrently with rendering; synchronize external writes if
your update loop changes nodes while another goroutine calls `Render`.

## Contributing

See [`CONTRIBUTING.md`](CONTRIBUTING.md) for the onboarding tour:
project layout, local dev setup, code conventions, the recipe-author
checklist, and the release / versioning process.

## License

[MIT](LICENSE)
