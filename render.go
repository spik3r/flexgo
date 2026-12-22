package flexgo

import (
	"image/color"

	"charm.land/lipgloss/v2"
)

// Render lays out the root using (w, h) as its available size. Root Flex and
// min/max do not select that size; content or overconstrained children may
// extend beyond it.
func (n *Node) Render(w, h int) string {
	out, _ := n.render(w, h, nil)
	return out
}

// render is the internal entry point used when a parent renders its child.
// parentBg is the parent container's Background, used to paint this node's
// margin area so it visually belongs to the parent.
// The second result distinguishes an empty zero-row allocation from a
// real blank row. Keep the painted text too, so horizontal joins and
// explicit overflow retain their previous behavior.
func (n *Node) render(w, h int, parentBg color.Color) (string, bool) {
	availW := w
	availH := h
	allocW := w
	allocH := h

	// ShowBorder suppresses Debug even when its zero Border draws no frame.
	// Reserve space only for the wrapper that will actually be rendered.
	showDebugFrame := n.Debug && !hasExplicitBorder(n)
	showBorderFrame := hasExplicitBorder(n) && n.Border != (lipgloss.Border{})
	if showBorderFrame || showDebugFrame {
		frameWidth := 2
		if showBorderFrame {
			// Lipgloss alternates side glyphs and fills only empty sides with spaces.
			sides := lipgloss.Border{Left: n.Border.Left, Right: n.Border.Right}
			if sides.Left == "" {
				sides.Left = " "
			}
			if sides.Right == "" {
				sides.Right = " "
			}
			frameWidth = sides.GetLeftSize() + sides.GetRightSize()
		}
		w -= frameWidth
		h -= 2
		if showDebugFrame {
			h-- // one extra row for the debug label
		}
		if w < 0 {
			w = 0
		}
		if h < 0 {
			h = 0
		}
	}

	margin := resolveSpacing(n.Margin, n.Margins)
	w -= margin.TotalWidth()
	h -= margin.TotalHeight()
	if w < 0 {
		w = 0
	}
	if h < 0 {
		h = 0
	}

	if n.Width > 0 && n.Width < w {
		w = n.Width
	}
	if n.Height > 0 && n.Height < h {
		h = n.Height
	}

	padding := resolveSpacing(n.Padding, n.Paddings)
	contentW := w - padding.TotalWidth()
	contentH := h - padding.TotalHeight()
	if contentW < 0 {
		contentW = 0
	}
	if contentH < 0 {
		contentH = 0
	}

	isLeaf := n.View != nil && len(n.Children) == 0

	ambientBg := n.Background
	if ambientBg == nil {
		ambientBg = parentBg
	}

	var inner string
	var emptyContent bool
	if isLeaf {
		inner = n.View(contentW, contentH)
		emptyContent = inner == ""
	} else {
		inner, emptyContent = n.renderChildren(contentW, contentH, ambientBg)
	}

	// Lipgloss treats an empty string as a physical row, and Width
	// padding would turn it into a visible blank row. A child with no
	// allocated rows and no returned content must not gain a row that
	// was never allocated. Preserve actual content and explicit wrappers,
	// which may intentionally overflow an overconstrained allocation.
	emptyZeroRows := availH == 0 && emptyContent &&
		!showBorderFrame && !showDebugFrame && padding == (Spacing{}) && margin == (Spacing{})

	boxStyle := lipgloss.NewStyle().Padding(padding.Top, padding.Right, padding.Bottom, padding.Left).Width(w)
	if !isLeaf {
		boxStyle = boxStyle.Height(h)
	}
	if n.Background != nil {
		boxStyle = boxStyle.Background(n.Background)
	}
	if n.Foreground != nil {
		boxStyle = boxStyle.Foreground(n.Foreground)
	}
	inner = boxStyle.Render(inner)

	if showBorderFrame {
		borderStyle := lipgloss.NewStyle().Border(n.Border)
		if n.BorderForeground != nil {
			borderStyle = borderStyle.BorderForeground(n.BorderForeground)
		}
		if n.BorderBackground != nil {
			borderStyle = borderStyle.BorderBackground(n.BorderBackground)
		}
		inner = borderStyle.Render(inner)
	} else if showDebugFrame {
		label := ClipView(func(int, int) string {
			return debugLabel(n.Name, allocW, allocH)
		})(w, 1)
		meta := lipgloss.NewStyle().Bold(true).Width(w).MaxWidth(w).Render(label)
		inner = lipgloss.JoinVertical(lipgloss.Left, meta, inner)
		inner = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("240")).
			Render(inner)
	}

	if margin != (Spacing{}) {
		inner = asymmetricMargin(inner, margin.Top, margin.Right, margin.Bottom, margin.Left, parentBg)
	}

	return applyAutoMargins(inner, n, availW, availH, parentBg), emptyZeroRows
}

// applyAutoMargins pushes a rendered node within its allocated slot
// when MarginLeftAuto/RightAuto/TopAuto/BottomAuto are set. Auto-margins
// only engage when there is spare space on the relevant axis.
func applyAutoMargins(inner string, n *Node, availW, availH int, parentBg color.Color) string {
	if n.MarginLeftAuto || n.MarginRightAuto {
		spare := availW - lipgloss.Width(inner)
		if spare > 0 {
			left, right := splitAuto(spare, n.MarginLeftAuto, n.MarginRightAuto)
			inner = asymmetricMargin(inner, 0, right, 0, left, parentBg)
		}
	}

	if n.MarginTopAuto || n.MarginBottomAuto {
		spare := availH - lipgloss.Height(inner)
		if spare > 0 {
			top, bottom := splitAuto(spare, n.MarginTopAuto, n.MarginBottomAuto)
			inner = asymmetricMargin(inner, top, 0, bottom, 0, parentBg)
		}
	}

	return inner
}

// splitAuto divides spare space between two auto-margin ends. Centering
// (both ends) gives the extra pixel to the trailing side.
func splitAuto(spare int, leading, trailing bool) (int, int) {
	switch {
	case leading && trailing:
		l := spare / 2
		return l, spare - l
	case leading:
		return spare, 0
	case trailing:
		return 0, spare
	}
	return 0, 0
}

func (n *Node) renderChildren(w, h int, ambientBg color.Color) (string, bool) {
	isRow := n.Dir == Row

	total := w
	if !isRow {
		total = h
	}

	sizes := resolveMainAxisSizes(total, n.Children, isRow, n.Gap)

	var parts []string
	var omitted []bool
	// A vertical gap is a real row even when its neighboring children
	// have zero height. A horizontal gap has no rows by itself.
	allEmptyRows := h == 0 && (isRow || n.Gap <= 0 || len(n.Children) <= 1)

	for i, child := range n.Children {
		var cw, ch int

		if isRow {
			cw = sizes[i]
			ch = h
		} else {
			cw = w
			ch = sizes[i]
		}

		// Main-axis min/max is already applied by resolveMainAxisSizes.
		// Clamp the cross axis here so a tall row or wide column child
		// can opt into a tighter/looser container size.
		if isRow {
			if child.MinHeight > 0 && ch < child.MinHeight {
				ch = child.MinHeight
			}
			if child.MaxHeight > 0 && ch > child.MaxHeight {
				ch = child.MaxHeight
			}
		} else {
			if child.MinWidth > 0 && cw < child.MinWidth {
				cw = child.MinWidth
			}
			if child.MaxWidth > 0 && cw > child.MaxWidth {
				cw = child.MaxWidth
			}
		}

		childView, emptyZeroRows := child.render(cw, ch, ambientBg)
		if !emptyZeroRows {
			allEmptyRows = false
		}
		if !isRow && emptyZeroRows {
			// Keep the logical slot for gap distribution, but do not pass
			// it to vertical joining (an empty string counts as a row).
			if omitted == nil {
				omitted = make([]bool, len(n.Children))
			}
			omitted[i] = true
			parts = append(parts, "")
			continue
		}

		align := n.Align
		if child.AlignSelf != nil {
			align = *child.AlignSelf
		}
		childView = applyAlign(childView, cw, ch, align, ambientBg)

		parts = append(parts, childView)
	}

	// Propagate the allocation metadata, not the joined bytes: an actual
	// one-row blank block at width zero can also be the empty string.
	// Retain the text for horizontal parents and let vertical parents
	// omit only the phantom zero rows.
	return join(parts, n.Dir, n.Justify, w, h, n.Gap, ambientBg, omitted...), allEmptyRows
}
