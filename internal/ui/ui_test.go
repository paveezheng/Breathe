package ui

import (
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/paveezheng/Breathe/internal/config"
	"github.com/paveezheng/Breathe/internal/engine"
)

func TestSquareEdgeDirections(t *testing.T) {
	h, w := 9, 17
	edges := buildSquareEdges(h, w)

	// Left edge: bottom-left (8,0) -> top-left (0,0)
	if edges[engine.PhaseInhale][0] != (point{8, 0}) || edges[engine.PhaseInhale][h-1] != (point{0, 0}) {
		t.Fatalf("unexpected left edge endpoints: %+v -> %+v", edges[engine.PhaseInhale][0], edges[engine.PhaseInhale][h-1])
	}
	// Top edge: top-left (0,0) -> top-right (0,16)
	if edges[engine.PhaseHoldTop][0] != (point{0, 0}) || edges[engine.PhaseHoldTop][w-1] != (point{0, 16}) {
		t.Fatalf("unexpected top edge endpoints")
	}
	// Right edge: top-right (0,16) -> bottom-right (8,16)
	if edges[engine.PhaseExhale][0] != (point{0, 16}) || edges[engine.PhaseExhale][h-1] != (point{8, 16}) {
		t.Fatalf("unexpected right edge endpoints")
	}
	// Bottom edge: bottom-right (8,16) -> bottom-left (8,0)
	if edges[engine.PhaseHoldBottom][0] != (point{8, 16}) || edges[engine.PhaseHoldBottom][w-1] != (point{8, 0}) {
		t.Fatalf("unexpected bottom edge endpoints")
	}
}

func TestModelFullLifecycleAndStaleTicks(t *testing.T) {
	cfg := config.Default()
	cfg.TotalDuration = 10 * time.Second
	cfg.StepDuration = 2 * time.Second // 8s cycle -> 2 graceful cycles = 16s
	cfg.Countdown = 3 * time.Second

	m := NewModel(cfg)
	if m.screen != ScreenSetup {
		t.Fatalf("expected ScreenSetup initially, got %v", m.screen)
	}

	// Adjust total duration +15s on Setup screen (cursor starts on fieldTotalDuration)
	updated, _ := m.Update(tea.KeyPressMsg{Code: tea.KeyRight})
	m = updated.(Model)
	if m.cfg.TotalDuration != 25*time.Second {
		t.Fatalf("expected total 25s after right key, got %v", m.cfg.TotalDuration)
	}

	// Move down to step duration and increase +1s (2s -> 3s)
	updated, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyDown})
	m = updated.(Model)
	updated, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyRight})
	m = updated.(Model)
	if m.cfg.StepDuration != 3*time.Second {
		t.Fatalf("expected step 3s after right key, got %v", m.cfg.StepDuration)
	}

	// Press Enter -> ScreenCountdown
	updated, cmd := m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	m = updated.(Model)
	if m.screen != ScreenCountdown || cmd == nil {
		t.Fatalf("expected ScreenCountdown with tick cmd, got screen=%v cmd=%v", m.screen, cmd != nil)
	}
	oldTickID := m.tickID

	// Stale tick ID should be ignored cleanly.
	updated, cmd = m.Update(tickMsg{id: oldTickID - 1, at: time.Now().Add(10 * time.Second)})
	m = updated.(Model)
	if m.screen != ScreenCountdown || cmd != nil {
		t.Fatalf("stale tick should be ignored")
	}

	// Advance past 3s countdown -> ScreenRunning
	tRunStart := m.countdownStart.Add(3 * time.Second)
	updated, _ = m.Update(tickMsg{id: m.tickID, at: tRunStart})
	m = updated.(Model)
	if m.screen != ScreenRunning {
		t.Fatalf("expected ScreenRunning after countdown, got %v", m.screen)
	}

	// Pause via Space
	updated, _ = m.Update(tea.KeyPressMsg{Code: tea.KeySpace})
	m = updated.(Model)
	if !m.eng.Snapshot(time.Now()).Paused {
		t.Fatalf("expected engine paused after space")
	}

	// Resume via Space
	updated, _ = m.Update(tea.KeyPressMsg{Code: tea.KeySpace})
	m = updated.(Model)
	if m.eng.Snapshot(time.Now()).Paused {
		t.Fatalf("expected engine resumed after second space")
	}

	// Advance enough time to finish graceful cycles (total 25s, cycle 12s -> 3 cycles = 36s)
	updated, _ = m.Update(tickMsg{id: m.tickID, at: m.lastNow.Add(40 * time.Second)})
	m = updated.(Model)
	if m.screen != ScreenCompleted {
		t.Fatalf("expected ScreenCompleted after session ends, got %v", m.screen)
	}
}

func TestViewsFitTerminalBounds(t *testing.T) {
	sizes := [][2]int{
		{80, 24},
		{100, 32},
		{64, 22},
		{50, 18},
		{38, 12}, // triggers tooSmall fallback
	}

	for _, themeName := range ThemeNames {
		for _, isDark := range []bool{true, false} {
			for _, sz := range sizes {
				w, h := sz[0], sz[1]
				cfg := config.Default()
				cfg.ThemeName = themeName
				m := NewModel(cfg)
				m.hasDarkBackground = isDark
				m.refreshTheme()
				m.width = w
				m.height = h

				// 1. Setup screen
				assertViewFits(t, "Setup", themeName, w, h, m.View().Content)

				// 2. Countdown screen
				t0 := time.Date(2026, 12, 7, 18, 0, 0, 0, time.UTC)
				m.beginSession(t0)
				m.countdownNow = t0.Add(1 * time.Second)
				assertViewFits(t, "Countdown", themeName, w, h, m.View().Content)

				// 3. Running screen across all 4 phases + finishing cycle + paused
				m.startBreathingNow(t0)
				for _, offset := range []time.Duration{
					2 * time.Second,  // PhaseInhale
					7 * time.Second,  // PhaseHoldTop
					12 * time.Second, // PhaseExhale
					17 * time.Second, // PhaseHoldBottom
					92 * time.Second, // FinishingCycle
				} {
					m.eng.Advance(t0.Add(offset))
					m.lastNow = t0.Add(offset)
					assertViewFits(t, "Running", themeName, w, h, m.View().Content)
				}
				m.eng.SetPaused(true, t0.Add(92*time.Second))
				assertViewFits(t, "Paused", themeName, w, h, m.View().Content)

				// 4. Completed screen
				m.eng.SetPaused(false, t0.Add(92*time.Second))
				m.eng.Advance(t0.Add(105 * time.Second))
				m.lastNow = t0.Add(105 * time.Second)
				m.screen = ScreenCompleted
				assertViewFits(t, "Completed", themeName, w, h, m.View().Content)
			}
		}
	}
}

func assertViewFits(t *testing.T, label, theme string, w, h int, content string) {
	t.Helper()
	lines := strings.Split(content, "\n")
	if len(lines) > h {
		t.Fatalf("%s (%s) at %dx%d overflowed height: got %d lines", label, theme, w, h, len(lines))
	}
	for i, line := range lines {
		if lw := lipgloss.Width(line); lw > w {
			t.Fatalf("%s (%s) at %dx%d line %d overflowed width: got %d > %d (%q)", label, theme, w, h, i, lw, w, line)
		}
	}
}
