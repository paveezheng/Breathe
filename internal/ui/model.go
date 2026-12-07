package ui

import (
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/paveezheng/Breathe/internal/config"
	"github.com/paveezheng/Breathe/internal/engine"
)

const frameInterval = 33 * time.Millisecond // ~30fps smooth animation

// Screen represents the active top-level view of the application.
type Screen int

const (
	ScreenSetup Screen = iota
	ScreenCountdown
	ScreenRunning
	ScreenCompleted
)

type tickMsg struct {
	id int
	at time.Time
}

// Model is the root Bubble Tea v2 model for Breathe.
type Model struct {
	cfg               config.Config
	screen            Screen
	setupCursor       setupField
	hasDarkBackground bool
	theme             Theme

	width  int
	height int

	tickID         int
	countdownStart time.Time
	countdownNow   time.Time

	eng     *engine.Engine
	lastNow time.Time
}

// NewModel creates an initialized Model from cfg.
func NewModel(cfg config.Config) Model {
	now := time.Now()
	m := Model{
		cfg:               cfg,
		screen:            ScreenSetup,
		hasDarkBackground: true,
		width:             80,
		height:            24,
		eng:               engine.New(cfg),
		lastNow:           now,
	}
	m.refreshTheme()
	if cfg.AutoStart {
		m.beginSession(now)
	}
	return m
}

func (m *Model) refreshTheme() {
	m.theme = ThemeByName(m.cfg.ThemeName, m.hasDarkBackground)
}

func (m *Model) beginSession(now time.Time) {
	m.tickID++
	m.eng = engine.New(m.cfg)
	m.lastNow = now
	if m.cfg.Countdown > 0 {
		m.screen = ScreenCountdown
		m.countdownStart = now
		m.countdownNow = now
	} else {
		m.screen = ScreenRunning
		m.eng.Start(now)
	}
}

func (m *Model) startBreathingNow(now time.Time) {
	m.tickID++
	m.screen = ScreenRunning
	m.lastNow = now
	m.eng.Start(now)
}

func (m Model) nextTick() tea.Cmd {
	id := m.tickID
	return tea.Tick(frameInterval, func(t time.Time) tea.Msg {
		return tickMsg{id: id, at: t}
	})
}

// Init kicks off background-color detection and starts ticking if auto-starting.
func (m Model) Init() tea.Cmd {
	cmds := []tea.Cmd{tea.RequestBackgroundColor}
	if m.screen == ScreenCountdown || m.screen == ScreenRunning {
		cmds = append(cmds, m.nextTick())
	}
	return tea.Batch(cmds...)
}
