package ui

import (
	"time"

	tea "charm.land/bubbletea/v2"
)

// Update handles Bubble Tea messages and drives the screen & animation state machine.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil

	case tea.BackgroundColorMsg:
		m.hasDarkBackground = msg.IsDark()
		m.refreshTheme()
		return m, nil

	case tickMsg:
		if msg.id != m.tickID {
			return m, nil
		}
		m.lastNow = msg.at
		return m.handleTick(msg.at)

	case tea.KeyPressMsg:
		return m.handleKey(msg)
	}

	return m, nil
}

func (m Model) handleTick(now time.Time) (tea.Model, tea.Cmd) {
	switch m.screen {
	case ScreenCountdown:
		m.countdownNow = now
		if now.Sub(m.countdownStart) >= m.cfg.Countdown {
			m.startBreathingNow(now)
			if m.cfg.Bell {
				return m, tea.Batch(m.nextTick(), tea.Raw("\a"))
			}
			return m, m.nextTick()
		}
		return m, m.nextTick()

	case ScreenRunning:
		res := m.eng.Advance(now)
		var cmds []tea.Cmd
		if m.cfg.Bell && (res.PhaseChanged || res.SessionCompleted) {
			cmds = append(cmds, tea.Raw("\a"))
		}
		if res.SessionCompleted {
			m.tickID++
			m.screen = ScreenCompleted
			if len(cmds) > 0 {
				return m, tea.Batch(cmds...)
			}
			return m, nil
		}
		cmds = append(cmds, m.nextTick())
		return m, tea.Batch(cmds...)
	}

	return m, nil
}

func (m Model) handleKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	keyStr := msg.String()
	keyCode := msg.Key().Code

	// Global quit keys.
	if keyStr == "ctrl+c" || keyStr == "q" {
		return m, tea.Quit
	}

	// Global theme cycle shortcut.
	if keyStr == "t" {
		m.cfg.ThemeName = NextThemeName(m.cfg.ThemeName)
		m.refreshTheme()
		return m, nil
	}

	// Global bell toggle shortcut.
	if keyStr == "b" {
		m.cfg.Bell = !m.cfg.Bell
		return m, nil
	}

	switch m.screen {
	case ScreenSetup:
		return m.handleSetupKey(keyStr, keyCode)
	case ScreenCountdown:
		return m.handleCountdownKey(keyStr, keyCode)
	case ScreenRunning:
		return m.handleRunningKey(keyStr, keyCode)
	case ScreenCompleted:
		return m.handleCompletedKey(keyStr, keyCode)
	}
	return m, nil
}

func (m Model) handleSetupKey(keyStr string, keyCode rune) (tea.Model, tea.Cmd) {
	switch {
	case keyCode == tea.KeyUp || keyStr == "k":
		m.setupCursor = (m.setupCursor - 1 + fieldCount) % fieldCount
	case keyCode == tea.KeyDown || keyStr == "j" || keyCode == tea.KeyTab:
		m.setupCursor = (m.setupCursor + 1) % fieldCount
	case keyCode == tea.KeyLeft || keyStr == "h" || keyStr == "-":
		m.adjustSetupField(-1)
	case keyCode == tea.KeyRight || keyStr == "l" || keyStr == "+" || keyStr == "=":
		m.adjustSetupField(1)
	case keyCode == tea.KeySpace || keyStr == "space" || keyStr == " ":
		if m.setupCursor == fieldBell {
			m.adjustSetupField(1)
			return m, nil
		}
		m.beginSession(time.Now())
		return m, m.nextTick()
	case keyCode == tea.KeyEnter:
		m.beginSession(time.Now())
		return m, m.nextTick()
	}
	return m, nil
}

func (m Model) handleCountdownKey(keyStr string, keyCode rune) (tea.Model, tea.Cmd) {
	switch {
	case keyCode == tea.KeyEnter || keyCode == tea.KeySpace || keyStr == "space" || keyStr == " ":
		m.startBreathingNow(time.Now())
		return m, m.nextTick()
	case keyCode == tea.KeyEsc || keyStr == "s":
		m.tickID++
		m.screen = ScreenSetup
		return m, nil
	}
	return m, nil
}

func (m Model) handleRunningKey(keyStr string, keyCode rune) (tea.Model, tea.Cmd) {
	now := time.Now()
	switch {
	case keyCode == tea.KeySpace || keyStr == "space" || keyStr == " " || keyStr == "p":
		m.eng.TogglePause(now)
		m.lastNow = now
		return m, nil
	case keyStr == "r":
		m.beginSession(now)
		return m, m.nextTick()
	case keyCode == tea.KeyEsc || keyStr == "s":
		m.tickID++
		m.screen = ScreenSetup
		return m, nil
	}
	return m, nil
}

func (m Model) handleCompletedKey(keyStr string, keyCode rune) (tea.Model, tea.Cmd) {
	switch {
	case keyCode == tea.KeyEnter || keyCode == tea.KeySpace || keyStr == "space" || keyStr == " " || keyStr == "r":
		m.beginSession(time.Now())
		return m, m.nextTick()
	case keyCode == tea.KeyEsc || keyStr == "s":
		m.screen = ScreenSetup
		return m, nil
	}
	return m, nil
}
