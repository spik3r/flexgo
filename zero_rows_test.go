package flexgo_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/spik3r/flexgo"
	"github.com/spik3r/flexgo/layouts"
)

func assertZeroRowBlock(t *testing.T, out string, w, h int, want []string) {
	t.Helper()
	if lipgloss.Width(out) != w || lipgloss.Height(out) != h {
		t.Fatalf("rendered %dx%d, want %dx%d: %q", lipgloss.Width(out), lipgloss.Height(out), w, h, out)
	}
	rows := strings.Split(ansi.Strip(out), "\n")
	for i := range rows {
		rows[i] = strings.TrimSpace(rows[i])
	}
	if !slices.Equal(rows, want) {
		t.Fatalf("rows=%q, want %q", rows, want)
	}
}

func TestZeroAllocatedRowsAcrossLayouts(t *testing.T) {
	for _, tc := range []struct {
		h, gap int
		want   []string
	}{
		{2, 0, []string{"A", "B"}},
		{3, 1, []string{"A", "", ""}},
		{5, 1, []string{"A", "", "B", "", "C"}},
		{3, 0, []string{"A", "B", "C"}},
		{4, 0, []string{"A", "", "B", "C"}},
	} {
		for _, recipe := range []string{"Col", "Grid", "AutoGrid"} {
			t.Run(fmt.Sprintf("%s-%dx%d-gap%d", recipe, 5, tc.h, tc.gap), func(t *testing.T) {
				var called []int
				cell := func(index int) func(int, int) string {
					return flexgo.ClipView(func(w, h int) string {
						called = append(called, index)
						return string(rune('A' + index))
					})
				}
				var root *flexgo.Node
				switch recipe {
				case "Col":
					root = &flexgo.Node{Dir: flexgo.Col, Gap: tc.gap, Children: []*flexgo.Node{
						{Flex: 1, View: cell(0)}, {Flex: 1, View: cell(1)}, {Flex: 1, View: cell(2)},
					}}
				case "Grid":
					root = layouts.Grid(3, 1, tc.gap, func(row, col, w, h int) string { return cell(row)(w, h) })
				case "AutoGrid":
					root = layouts.AutoGrid(5, tc.gap, cell(0), cell(1), cell(2))
				}
				assertZeroRowBlock(t, root.Render(5, tc.h), 5, tc.h, tc.want)
				wantCalls := []int{0, 1, 2}[:min(3, tc.h-2*tc.gap)]
				if !slices.Equal(called, wantCalls) {
					t.Fatalf("bounded callbacks=%v, want %v", called, wantCalls)
				}
			})
		}
	}
}

func TestZeroRowRetainsGapsAndCallsView(t *testing.T) {
	for _, justify := range []flexgo.Justify{flexgo.JustifyStart, flexgo.JustifyEnd, flexgo.JustifyCenter, flexgo.JustifySpaceBetween} {
		for _, tc := range []struct {
			zeroIndex   int
			wantWithGap []string
		}{
			{0, []string{"", "A", "", "B"}},
			{1, []string{"A", "", "", "B"}},
			{2, []string{"A", "", "B", ""}},
		} {
			for _, gap := range []int{0, 1} {
				t.Run(fmt.Sprintf("justify%d-zero%d-gap%d", justify, tc.zeroIndex, gap), func(t *testing.T) {
					var heights []int
					children := make([]*flexgo.Node, 3)
					label := 'A'
					for i := range children {
						if i == tc.zeroIndex {
							children[i] = &flexgo.Node{Flex: 1, View: func(w, h int) string {
								heights = append(heights, h)
								return ""
							}}
							continue
						}
						text := string(label)
						label++
						children[i] = &flexgo.Node{Height: 1, View: func(w, h int) string {
							heights = append(heights, h)
							return text
						}}
					}
					root := &flexgo.Node{Dir: flexgo.Col, Justify: justify, Gap: gap, Children: children}
					want := []string{"A", "B"}
					if gap == 1 {
						want = tc.wantWithGap
					}
					assertZeroRowBlock(t, root.Render(5, 2+2*gap), 5, 2+2*gap, want)
					wantHeights := []int{1, 1, 1}
					wantHeights[tc.zeroIndex] = 0
					if !slices.Equal(heights, wantHeights) {
						t.Errorf("raw callbacks=%v, want %v", heights, wantHeights)
					}
				})
			}
		}
	}
}

func TestZeroRowNestedAndPositiveBlank(t *testing.T) {
	for _, w := range []int{0, 6} {
		t.Run(fmt.Sprint(w), func(t *testing.T) {
			var dimensions [][2]int
			nested := &flexgo.Node{Dir: flexgo.Row, Gap: 1, Children: []*flexgo.Node{
				{View: func(w, h int) string { dimensions = append(dimensions, [2]int{w, h}); return "" }},
				{View: func(w, h int) string { dimensions = append(dimensions, [2]int{w, h}); return "" }},
			}}
			root := &flexgo.Node{Dir: flexgo.Col, Children: []*flexgo.Node{
				{Height: 1, View: func(w, h int) string { return "" }}, nested,
				{Height: 1, View: flexgo.ClipView(func(w, h int) string { return "B" })},
			}}
			want := []string{"", "B"}
			if w == 0 {
				want[1] = ""
			}
			assertZeroRowBlock(t, root.Render(w, 2), w, 2, want)
			if len(dimensions) != 2 || dimensions[0][1] != 0 || dimensions[1][1] != 0 {
				t.Fatalf("nested zero-height callbacks=%v", dimensions)
			}
			if w == 0 && (dimensions[0][0] != 0 || dimensions[1][0] != 0) {
				t.Fatalf("nested zero-width callbacks=%v", dimensions)
			}
		})
	}
}

func TestZeroRowPreservesExplicitOverflow(t *testing.T) {
	for _, tc := range []struct {
		name   string
		node   *flexgo.Node
		marker string
	}{
		{"unbounded content", &flexgo.Node{View: func(int, int) string { return "OVER" }}, "OVER"},
		{"border", &flexgo.Node{ShowBorder: true, Border: lipgloss.NormalBorder(), View: func(int, int) string { return "" }}, "┌"},
		{"debug", &flexgo.Node{Debug: true, Name: "debug", View: func(int, int) string { return "" }}, "╭"},
		{"padding", &flexgo.Node{Padding: 1, View: func(int, int) string { return "" }}, ""},
		{"margin", &flexgo.Node{Margin: 1, View: func(int, int) string { return "" }}, ""},
		{"nested fixed row", &flexgo.Node{Dir: flexgo.Col, Children: []*flexgo.Node{{Height: 1, View: func(int, int) string { return "FIXED" }}}}, "FIXED"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := &flexgo.Node{Dir: flexgo.Col, Children: []*flexgo.Node{{Height: 1, View: func(int, int) string { return "A" }}, tc.node}}
			out := root.Render(8, 1)
			if lipgloss.Height(out) <= 1 || !strings.Contains(out, tc.marker) {
				t.Fatalf("explicit overflow was clipped: %q", out)
			}
		})
	}
}

// These nested blocks overflow by an actual blank row even at width zero.
// The joined bytes cannot distinguish that row from an omitted zero row.
func TestZeroRowPreservesNestedRealBlankOverflow(t *testing.T) {
	for _, tc := range []struct {
		name string
		node *flexgo.Node
	}{
		{"fixed row", &flexgo.Node{Dir: flexgo.Col, Children: []*flexgo.Node{{Height: 1, View: func(int, int) string { return "" }}}}},
		{"positive cross-axis row", &flexgo.Node{Dir: flexgo.Row, Children: []*flexgo.Node{{MinHeight: 1, View: func(int, int) string { return "" }}}}},
		{"vertical gap", &flexgo.Node{Dir: flexgo.Col, Gap: 1, Children: []*flexgo.Node{{}, {}}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := &flexgo.Node{Dir: flexgo.Col, Children: []*flexgo.Node{
				{Height: 1, View: func(int, int) string { return "" }}, tc.node,
			}}
			assertZeroRowBlock(t, root.Render(0, 1), 0, 2, []string{"", ""})
		})
	}
}
