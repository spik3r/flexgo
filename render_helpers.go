package flexgo

import (
	"image/color"
	"strconv"

	"charm.land/lipgloss/v2"
)

func resolveSpacing(shorthand int, sides Spacing) Spacing {
	if sides != (Spacing{}) {
		return sides
	}
	if shorthand == 0 {
		return Spacing{}
	}
	return Spacing{Top: shorthand, Right: shorthand, Bottom: shorthand, Left: shorthand}
}

func hasExplicitBorder(n *Node) bool {
	return n.ShowBorder
}

func debugLabel(name string, w, h int) string {
	label := ""
	if name != "" {
		label = name + " "
	}
	return label + "(" + strconv.Itoa(w) + "," + strconv.Itoa(h) + ")"
}

func clampMainAxis(child *Node, size int, isRow bool) int {
	if isRow {
		if child.MinWidth > 0 && size < child.MinWidth {
			size = child.MinWidth
		}
		if child.MaxWidth > 0 && size > child.MaxWidth {
			size = child.MaxWidth
		}
		return size
	}

	if child.MinHeight > 0 && size < child.MinHeight {
		size = child.MinHeight
	}
	if child.MaxHeight > 0 && size > child.MaxHeight {
		size = child.MaxHeight
	}
	return size
}

func resolveMainAxisSizes(total int, children []*Node, isRow bool, gap int) []int {
	sizes := distribute(total, children, isRow, gap)
	if len(children) == 0 {
		return sizes
	}

	totalContent := max(0, contentBudget(total, gap, len(children)))

	frozen := make([]bool, len(children))

	for {
		changed := false

		for i, child := range children {
			if frozen[i] {
				continue
			}
			clamped := clampMainAxis(child, sizes[i], isRow)
			if clamped != sizes[i] {
				sizes[i] = clamped
				frozen[i] = true
				changed = true
			}
		}

		if !changed {
			break
		}

		remainingContent := totalContent
		remainingChildren := make([]*Node, 0, len(children))
		remainingIndices := make([]int, 0, len(children))
		for i, child := range children {
			if frozen[i] {
				if sizes[i] >= remainingContent {
					remainingContent = 0
				} else {
					remainingContent -= sizes[i]
				}
				continue
			}
			remainingChildren = append(remainingChildren, child)
			remainingIndices = append(remainingIndices, i)
		}

		if len(remainingChildren) == 0 {
			break
		}

		redistributed := distribute(remainingContent, remainingChildren, isRow, 0)
		for i, idx := range remainingIndices {
			sizes[idx] = redistributed[i]
		}
	}

	return sizes
}

// omitted marks zero-row slots. They still count as logical siblings when
// calculating gaps, but have no physical extent or text in the joined block.
func join(parts []string, dir Direction, justify Justify, totalW, totalH int, gap int, bg color.Color, omitted ...bool) string {
	if len(parts) == 0 {
		return ""
	}

	cross := totalH
	if dir == Col {
		cross = totalW
	}

	if justify == JustifyStart {
		return interleave(parts, dir, gap, bg, cross, omitted...)
	}

	totalSize := 0
	for i, p := range parts {
		if rowOmitted(omitted, i) {
			continue
		}
		if dir == Row {
			totalSize += lipgloss.Width(p)
		} else {
			totalSize += lipgloss.Height(p)
		}
	}

	containerSize := totalW
	if dir == Col {
		containerSize = totalH
	}

	minGap := gap
	if minGap < 0 {
		minGap = 0
	}
	remaining := containerSize - totalSize - minGap*(len(parts)-1)

	switch justify {
	case JustifyCenter:
		pad := remaining / 2
		centered := interleave(parts, dir, gap, bg, cross, omitted...)
		lead := spacer(dir, pad, bg, cross)
		return surround(dir, lead, centered, spacer(dir, remaining-pad, bg, cross))
	case JustifyEnd:
		withGap := interleave(parts, dir, gap, bg, cross, omitted...)
		return surround(dir, spacer(dir, remaining, bg, cross), withGap, "")
	case JustifySpaceBetween:
		if len(parts) == 1 {
			if rowOmitted(omitted, 0) {
				return ""
			}
			return parts[0]
		}
		if remaining <= 0 {
			return interleave(parts, dir, minGap, bg, cross, omitted...)
		}
		space := minGap + remaining/(len(parts)-1)
		extra := remaining % (len(parts) - 1)
		var out []string
		for i, part := range parts {
			if !rowOmitted(omitted, i) {
				out = append(out, part)
			}
			if i == len(parts)-1 {
				break
			}
			gapSize := space
			if i < extra {
				gapSize++
			}
			if gapSize > 0 {
				out = append(out, spacer(dir, gapSize, bg, cross))
			}
		}
		return concat(out, dir)
	default:
		return interleave(parts, dir, 0, bg, cross, omitted...)
	}
}

func spacer(dir Direction, size int, bg color.Color, cross int) string {
	if size <= 0 {
		return ""
	}

	style := lipgloss.NewStyle()
	if bg != nil {
		style = style.Background(bg)
	}
	if dir == Row {
		style = style.Width(size)
		if cross > 0 {
			style = style.Height(cross)
		}
	} else {
		style = style.Height(size)
		if cross > 0 {
			style = style.Width(cross)
		}
	}
	return style.Render("")
}

func asymmetricMargin(content string, top, right, bottom, left int, bg color.Color) string {
	if top == 0 && right == 0 && bottom == 0 && left == 0 {
		return content
	}

	contentW := lipgloss.Width(content)
	contentH := lipgloss.Height(content)

	bgStyle := lipgloss.NewStyle()
	if bg != nil {
		bgStyle = bgStyle.Background(bg)
	}

	middleParts := []string{}
	if left > 0 {
		middleParts = append(middleParts, bgStyle.Width(left).Height(contentH).Render(""))
	}
	middleParts = append(middleParts, content)
	if right > 0 {
		middleParts = append(middleParts, bgStyle.Width(right).Height(contentH).Render(""))
	}
	middle := lipgloss.JoinHorizontal(lipgloss.Top, middleParts...)

	totalW := contentW + left + right

	parts := []string{}
	if top > 0 {
		parts = append(parts, bgStyle.Width(totalW).Height(top).Render(""))
	}
	parts = append(parts, middle)
	if bottom > 0 {
		parts = append(parts, bgStyle.Width(totalW).Height(bottom).Render(""))
	}
	return lipgloss.JoinVertical(lipgloss.Left, parts...)
}

func concat(parts []string, dir Direction) string {
	if dir == Row {
		return lipgloss.JoinHorizontal(lipgloss.Top, parts...)
	}
	return lipgloss.JoinVertical(lipgloss.Left, parts...)
}

// surround concatenates lead + mid + trail in the main-axis direction,
// skipping empty segments so callers don't produce spurious blank rows
// or columns when a side has no spacer.
func surround(dir Direction, lead, mid, trail string) string {
	parts := make([]string, 0, 3)
	if lead != "" {
		parts = append(parts, lead)
	}
	parts = append(parts, mid)
	if trail != "" {
		parts = append(parts, trail)
	}
	return concat(parts, dir)
}

func rowOmitted(omitted []bool, index int) bool {
	return len(omitted) > 0 && omitted[index]
}

func interleave(parts []string, dir Direction, gap int, bg color.Color, cross int, omitted ...bool) string {
	if gap <= 0 && len(omitted) == 0 {
		return concat(parts, dir)
	}
	var out []string

	for i, p := range parts {
		if !rowOmitted(omitted, i) {
			out = append(out, p)
		}
		if gap > 0 && i < len(parts)-1 {
			out = append(out, spacer(dir, gap, bg, cross))
		}
	}

	return concat(out, dir)
}
