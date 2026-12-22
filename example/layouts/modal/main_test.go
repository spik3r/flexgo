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
