package main

import (
	"fmt"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

func send(m model, msg tea.Msg) model {
	next, _ := m.Update(msg)
	return next.(model)
}

func sentinelModel() model {
	m := initialModel()
	m.lines = nil
	for i := 1; i <= 40; i++ {
		m.lines = append(m.lines, fmt.Sprintf("SENTINEL-%02d", i))
	}
	return m
}

func assertViewport(t *testing.T, m model, first, last int) {
	t.Helper()
	got := ansi.Strip(m.View().Content)
	if m.scroll != first-1 || m.viewportHeight() != last-first+1 {
		t.Errorf("offset=%d viewport=%d, want offset=%d viewport=%d", m.scroll, m.viewportHeight(), first-1, last-first+1)
	}
	for i := 1; i <= len(m.lines); i++ {
		line := fmt.Sprintf("SENTINEL-%02d", i)
		if strings.Contains(got, line) != (i >= first && i <= last) {
			t.Errorf("unexpected visibility of %s for range %d-%d", line, first, last)
		}
	}
	pos := fmt.Sprintf("line %d/%d", first, len(m.lines))
	if !strings.Contains(got, pos) {
		t.Errorf("footer missing %q", pos)
	}
	var bar []rune
	for _, row := range strings.Split(got, "\n") {
		if strings.Contains(row, "SENTINEL-") {
			for _, ch := range row {
				if ch == '█' || ch == '░' {
					bar = append(bar, ch)
				}
			}
		}
	}
	if len(bar) != last-first+1 {
		t.Errorf("scrollbar rows=%d, want %d", len(bar), last-first+1)
	} else if first == 1 && bar[0] != '█' {
		t.Error("Home thumb is not at top")
	} else if last == len(m.lines) && bar[len(bar)-1] != '█' {
		t.Error("End thumb is not at bottom")
	}
}

func TestModalEndAndResize(t *testing.T) {
	m := send(sentinelModel(), tea.WindowSizeMsg{Width: 80, Height: 12})
	m = send(m, tea.KeyPressMsg{Code: tea.KeyEnd})
	assertViewport(t, m, 39, 40)
	m = send(m, tea.WindowSizeMsg{Width: 80, Height: 40})
	assertViewport(t, m, 26, 40)
	m = send(m, tea.KeyPressMsg{Code: tea.KeyHome})
	assertViewport(t, m, 1, 15)
}

func TestModalOrdinaryScrolling(t *testing.T) {
	m := send(sentinelModel(), tea.WindowSizeMsg{Width: 80, Height: 24})
	assertViewport(t, m, 1, 7)
	m = send(m, tea.KeyPressMsg{Code: 'k', Text: "k"})
	assertViewport(t, m, 1, 7)
	m = send(m, tea.KeyPressMsg{Code: 'j', Text: "j"})
	assertViewport(t, m, 2, 8)
	m = send(m, tea.KeyPressMsg{Code: tea.KeyEnd})
	assertViewport(t, m, 34, 40)
	m = send(m, tea.KeyPressMsg{Code: 'j', Text: "j"})
	assertViewport(t, m, 34, 40)
	m = send(m, tea.KeyPressMsg{Code: 'k', Text: "k"})
	assertViewport(t, m, 33, 39)
}

func TestModalNoViewport(t *testing.T) {
	for _, size := range []tea.WindowSizeMsg{{Width: 80, Height: 10}, {Width: 9, Height: 24}, {Width: 0, Height: 0}} {
		t.Run(fmt.Sprintf("%dx%d", size.Width, size.Height), func(t *testing.T) {
			m := send(sentinelModel(), tea.WindowSizeMsg{Width: 80, Height: 24})
			m = send(m, tea.KeyPressMsg{Code: tea.KeyEnd})
			m = send(m, size)
			m = send(m, tea.KeyPressMsg{Code: tea.KeyEnd})
			m = send(m, tea.KeyPressMsg{Code: 'j', Text: "j"})
			if m.viewportHeight() != 0 || m.maxScroll() != 0 || m.scroll != 0 {
				t.Errorf("no visible viewport retained scroll: height=%d max=%d offset=%d", m.viewportHeight(), m.maxScroll(), m.scroll)
			}
			got := ansi.Strip(m.View().Content)
			if strings.Contains(got, "SENTINEL-") || strings.ContainsAny(got, "█░") {
				t.Error("rendered code or scrollbar without a usable viewport")
			}
			m = send(m, tea.WindowSizeMsg{Width: 80, Height: 24})
			assertViewport(t, m, 1, 7)
		})
	}
}

func assertCodePanelRows(t *testing.T, m model, panelW, panelH int) []string {
	t.Helper()
	rendered := m.renderCodePanel(panelW, panelH)
	rows := strings.Split(ansi.Strip(rendered), "\n")
	if len(rows) != panelH {
		t.Fatalf("scroll=%d panel displayed %d rows, want %d", m.scroll, len(rows), panelH)
	}
	for i, row := range rows {
		if ansi.StringWidth(row) != panelW {
			t.Fatalf("scroll=%d panel row %d has %d cells, want %d: %q", m.scroll, i, ansi.StringWidth(row), panelW, row)
		}
		if i > 0 && i < len(rows)-1 && !strings.HasSuffix(row, "█│") && !strings.HasSuffix(row, "░│") {
			t.Fatalf("scroll=%d scrollbar missing beside source row %d: %q", m.scroll, i, row)
		}
	}
	return rows
}

func TestModalSampleRowsStayWithinPanelWhileScrolling(t *testing.T) {
	for _, width := range []int{40, 60, 80, 100, 120} {
		m := send(initialModel(), tea.WindowSizeMsg{Width: width, Height: 24})
		panelW, panelH := panelSize(width-4, 24-8)
		for step := range 15 {
			t.Run(fmt.Sprintf("%d-step%d", width, step), func(t *testing.T) {
				assertCodePanelRows(t, m, panelW, panelH)
			})
			m = send(m, tea.KeyPressMsg{Code: 'j', Text: "j"})
		}
	}
}

func TestModalLongCodeLinesKeepFollowingRowsAligned(t *testing.T) {
	// At 80x24 the code panel is 50x9, with 45 cells for source text
	// after border, spacer, scrollbar and leading padding.
	for _, tc := range []struct {
		name, line, want string
	}{
		{"ASCII", strings.Repeat("A", 80), strings.Repeat("A", 45)},
		{"CJK", strings.Repeat("界", 30), strings.Repeat("界", 22)},
		{"keycap", "X" + strings.Repeat("1️⃣", 40), "X" + strings.Repeat("1️⃣", 22)},
		{"combining", strings.Repeat("e\u0301", 60), strings.Repeat("e\u0301", 45)},
		{"tabs", "A\t" + strings.Repeat("B", 60), "A    " + strings.Repeat("B", 40)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := send(initialModel(), tea.WindowSizeMsg{Width: 80, Height: 24})
			m.lines = []string{tc.line + "TAIL", "SECOND-EXACT", "THIRD-EXACT", "FOURTH-EXACT", "FIFTH-EXACT", "SIXTH-EXACT", "SEVENTH-EXACT", "EIGHTH-EXACT"}
			rows := assertCodePanelRows(t, m, 50, 9)
			if got := strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(rows[1], "│"), "█│")); got != tc.want {
				t.Fatalf("first source row %q, want %q", got, tc.want)
			}
			for i, marker := range m.lines[1:7] {
				if !strings.Contains(rows[i+2], marker) {
					t.Fatalf("source row %d displaced: %q", i+2, rows[i+2])
				}
			}
			if strings.Contains(strings.Join(rows, "\n"), "EIGHTH-EXACT") || m.lines[0] != tc.line+"TAIL" {
				t.Fatal("scroll bounds or original source changed")
			}
		})
	}
}

func TestModalOneCellCodeWidthDropsWideGrapheme(t *testing.T) {
	m := send(initialModel(), tea.WindowSizeMsg{Width: 10, Height: 24})
	m.lines = []string{"界TAIL", "X", "Y"}
	rows := assertCodePanelRows(t, m, 6, 9)
	if strings.Contains(rows[1], "界") || strings.Contains(rows[1], "T") || !strings.Contains(rows[2], "X") || !strings.Contains(rows[3], "Y") {
		t.Fatalf("wide grapheme escaped a one-cell source allocation: %q", rows)
	}
}
