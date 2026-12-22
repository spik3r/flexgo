package flexgo

import (
	"fmt"
	"reflect"
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
)

func TestValidateHappy(t *testing.T) {
	root := VBox(
		&Node{Height: 3, View: func(w, h int) string { return "" }},
		&Node{Flex: 1, View: func(w, h int) string { return "" }},
	)
	if err := Validate(root); err != nil {
		t.Fatalf("expected nil, got %v", err)
	}
}

func TestValidateDetectsConflicts(t *testing.T) {
	cases := []struct {
		name string
		node *Node
		want string
	}{
		{"view+children", &Node{View: func(int, int) string { return "" }, Children: []*Node{{}}}, "View and Children"},
		{"padding+paddings", &Node{Padding: 1, Paddings: Spacing{Top: 1}}, "Padding and Paddings"},
		{"margin+margins", &Node{Margin: 1, Margins: Spacing{Top: 1}}, "Margin and Margins"},
		{"negative flex", &Node{Flex: -1}, "negative Flex"},
		{"negative width", &Node{Width: -1}, "negative Width"},
		{"negative min width", &Node{MinWidth: -1}, "negative MinWidth"},
		{"negative max width", &Node{MaxWidth: -1}, "negative MaxWidth"},
		{"negative min height", &Node{MinHeight: -1}, "negative MinHeight"},
		{"negative max height", &Node{MaxHeight: -1}, "negative MaxHeight"},
		{"min>max width", &Node{MinWidth: 10, MaxWidth: 5}, "MinWidth"},
		{"min>max height", &Node{MinHeight: 10, MaxHeight: 5}, "MinHeight"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := Validate(tc.node)
			if err == nil {
				t.Fatalf("expected error, got nil")
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("expected %q in error, got %q", tc.want, err.Error())
			}
		})
	}
}

func TestValidateJoinsNegativeBoundsAcrossTree(t *testing.T) {
	root := &Node{
		MinWidth: -1,
		MaxWidth: -2,
		Children: []*Node{
			{Name: "named", MinHeight: -3},
			{MaxHeight: -4},
			nil,
		},
	}
	err := Validate(root)
	if err == nil {
		t.Fatal("expected joined diagnostics")
	}
	for _, want := range []string{
		"root: negative MinWidth (-1)",
		"root: negative MaxWidth (-2)",
		"root.named: negative MinHeight (-3)",
		"root.Children[1]: negative MaxHeight (-4)",
		"root.Children[2]: nil node",
	} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("missing %q in %q", want, err.Error())
		}
	}
	joined, ok := err.(interface{ Unwrap() []error })
	if !ok || len(joined.Unwrap()) != 5 {
		t.Fatalf("expected five joined diagnostics, got %v", err)
	}
}

func TestValidateAllowsUnsetAndValidBounds(t *testing.T) {
	if err := Validate(nil); err != nil {
		t.Fatalf("nil root should be valid, got %v", err)
	}
	for _, node := range []*Node{
		{MinWidth: 0, MaxWidth: 0, MinHeight: 0, MaxHeight: 0},
		{MinWidth: 2, MaxWidth: 2, MinHeight: 1, MaxHeight: 3},
		{MinWidth: 2, MaxHeight: 3},
	} {
		if err := Validate(node); err != nil {
			t.Fatalf("valid bounds should pass: %+v: %v", node, err)
		}
	}
}

func TestValidateBoundInteractions(t *testing.T) {
	maxInt := int(^uint(0) >> 1)
	minInt := -maxInt - 1
	cases := []struct {
		name     string
		min, max int
		negative []string
		order    bool
	}{
		{name: "negative min positive max", min: minInt, max: maxInt, negative: []string{"min"}},
		{name: "positive min negative max", min: 1, max: minInt, negative: []string{"max"}},
		{name: "both negative", min: -2, max: -1, negative: []string{"min", "max"}},
		{name: "unset min", min: 0, max: 3},
		{name: "unset max", min: 3, max: 0},
		{name: "equal positive", min: 3, max: 3},
		{name: "positive min above max", min: maxInt, max: 1, order: true},
	}

	for _, axis := range []string{"Width", "Height"} {
		for _, tc := range cases {
			t.Run(axis+"/"+tc.name, func(t *testing.T) {
				node := &Node{}
				if axis == "Width" {
					node.MinWidth, node.MaxWidth = tc.min, tc.max
				} else {
					node.MinHeight, node.MaxHeight = tc.min, tc.max
				}

				var want []string
				for _, bound := range tc.negative {
					value := tc.min
					if bound == "max" {
						value = tc.max
					}
					want = append(want, fmt.Sprintf("root: negative %s%s (%d)", strings.ToUpper(bound[:1])+bound[1:], axis, value))
				}
				if tc.order {
					want = append(want, fmt.Sprintf("root: Min%s (%d) > Max%s (%d)", axis, tc.min, axis, tc.max))
				}

				var got []string
				if err := Validate(node); err != nil {
					joined, ok := err.(interface{ Unwrap() []error })
					if !ok {
						t.Fatalf("expected joined diagnostics, got %T: %v", err, err)
					}
					for _, issue := range joined.Unwrap() {
						got = append(got, issue.Error())
					}
				}
				if !reflect.DeepEqual(got, want) {
					t.Fatalf("diagnostics = %q, want %q", got, want)
				}
			})
		}
	}
}

func TestValidateNegativeSpacing(t *testing.T) {
	minInt := -int(^uint(0)>>1) - 1
	cases := []struct {
		name  string
		node  *Node
		value int
	}{
		{"Padding", &Node{Padding: minInt}, minInt},
		{"Paddings.Top", &Node{Paddings: Spacing{Top: -1}}, -1},
		{"Paddings.Right", &Node{Paddings: Spacing{Right: -1}}, -1},
		{"Paddings.Bottom", &Node{Paddings: Spacing{Bottom: -1}}, -1},
		{"Paddings.Left", &Node{Paddings: Spacing{Left: -1}}, -1},
		{"Margin", &Node{Margin: -1}, -1},
		{"Margins.Top", &Node{Margins: Spacing{Top: -1}}, -1},
		{"Margins.Right", &Node{Margins: Spacing{Right: -1}}, -1},
		{"Margins.Bottom", &Node{Margins: Spacing{Bottom: -1}}, -1},
		{"Margins.Left", &Node{Margins: Spacing{Left: minInt}}, minInt},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			want := fmt.Sprintf("root: negative %s (%d)", tc.name, tc.value)
			err := Validate(tc.node)
			if err == nil || err.Error() != want {
				t.Fatalf("Validate = %v, want %q", err, want)
			}
		})
	}
}

func TestValidateJoinsSpacingDiagnosticsInTreeOrder(t *testing.T) {
	root := &Node{
		Padding:  -1,
		Paddings: Spacing{Top: -2, Right: -3, Bottom: -4, Left: -5},
		Margin:   -6,
		Margins:  Spacing{Top: -7, Right: -8, Bottom: -9, Left: -10},
		Children: []*Node{
			{Name: "named", Padding: -11, Paddings: Spacing{Top: 1}},
			{Margins: Spacing{Right: -12}, MarginRightAuto: true},
		},
	}
	want := []string{
		"root: Padding and Paddings both set; Paddings wins",
		"root: Margin and Margins both set; Margins wins",
		"root: negative Padding (-1)",
		"root: negative Paddings.Top (-2)",
		"root: negative Paddings.Right (-3)",
		"root: negative Paddings.Bottom (-4)",
		"root: negative Paddings.Left (-5)",
		"root: negative Margin (-6)",
		"root: negative Margins.Top (-7)",
		"root: negative Margins.Right (-8)",
		"root: negative Margins.Bottom (-9)",
		"root: negative Margins.Left (-10)",
		"root.named: Padding and Paddings both set; Paddings wins",
		"root.named: negative Padding (-11)",
		"root.Children[1]: negative Margins.Right (-12)",
	}
	err := Validate(root)
	joined, ok := err.(interface{ Unwrap() []error })
	if !ok {
		t.Fatalf("expected joined diagnostics, got %T: %v", err, err)
	}
	var got []string
	for _, issue := range joined.Unwrap() {
		got = append(got, issue.Error())
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("diagnostics = %q, want %q", got, want)
	}
}

func TestValidateAllowsNonnegativeSpacing(t *testing.T) {
	// Spacing validation must not treat auto margins or intentional fixed/min
	// allocation overflow as errors.
	for _, node := range []*Node{
		{},
		{Padding: 1, Margin: 2},
		{Paddings: Spacing{Top: 1, Right: 2, Left: 3}, Margins: Spacing{Bottom: 2}},
		{Margins: Spacing{Left: 1}, MarginLeftAuto: true, MarginRightAuto: true, MarginTopAuto: true, MarginBottomAuto: true},
		{Width: 2, MinWidth: 10, Height: 1, MinHeight: 6, Padding: 7, Margin: 8},
	} {
		if err := Validate(node); err != nil {
			t.Fatalf("nonnegative spacing should pass: %+v: %v", node, err)
		}
	}
}

func TestValidateRecursesIntoChildren(t *testing.T) {
	root := VBox(
		&Node{Name: "bad-child", Padding: 1, Paddings: Spacing{Top: 1}},
	)
	err := Validate(root)
	if err == nil || !strings.Contains(err.Error(), "bad-child") {
		t.Fatalf("expected error naming child, got %v", err)
	}
}

func TestInspectShowsStructure(t *testing.T) {
	root := &Node{
		Dir:  Col,
		Name: "root",
		Gap:  1,
		Children: []*Node{
			{Height: 3, Name: "header", View: func(int, int) string { return "" }},
			{Flex: 1, Name: "body", ShowBorder: true, Border: lipgloss.NormalBorder()},
		},
	}
	out := Inspect(root)
	for _, want := range []string{"VBox", `"root"`, "gap=1", "Leaf", `"header"`, "h=3", `"body"`, "flex=1", "border"} {
		if !strings.Contains(out, want) {
			t.Errorf("Inspect output missing %q\n--- output ---\n%s", want, out)
		}
	}
}

func TestInspectNilRoot(t *testing.T) {
	if got := Inspect(nil); got != "<nil>\n" {
		t.Errorf("Inspect(nil) = %q, want <nil>\\n", got)
	}
}
