package ui

import (
	"fmt"
	"math"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/paveezheng/Breathe/internal/config"
	"github.com/paveezheng/Breathe/internal/engine"
)

type keyHint struct {
	key  string
	desc string
}

// View renders the active screen in a full-window AltScreen view.
func (m Model) View() tea.View {
	var content string
	if m.width < 46 || m.height < 18 {
		content = m.renderTooSmallView()
	} else {
		switch m.screen {
		case ScreenSetup:
			content = m.renderSetupView()
		case ScreenCountdown:
			content = m.renderCountdownView()
		case ScreenRunning:
			content = m.renderRunningView()
		case ScreenCompleted:
			content = m.renderCompletedView()
		}
	}

	placed := lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, content)
	v := tea.NewView(placed)
	v.AltScreen = true
	v.WindowTitle = "Breathe · 方块呼吸训练"

	// Reflect live session progress in terminals that support OSC progress bars.
	if m.screen == ScreenRunning {
		snap := m.eng.Snapshot(m.lastNow)
		state := tea.ProgressBarDefault
		if snap.Paused {
			state = tea.ProgressBarWarning
		}
		v.ProgressBar = tea.NewProgressBar(state, int(math.Round(snap.OverallProgress*100)))
	}

	return v
}

func (m Model) renderTooSmallView() string {
	theme := m.theme
	msg := lipgloss.JoinVertical(
		lipgloss.Center,
		lipgloss.NewStyle().Foreground(theme.Accent).Bold(true).Render("◈ BREATHE"),
		"",
		lipgloss.NewStyle().Foreground(theme.PrimaryText).Render("终端窗口过小，请稍微放大窗口"),
		lipgloss.NewStyle().Foreground(theme.SubtleText).Render(fmt.Sprintf("当前 %dx%d · 建议至少 54x20", m.width, m.height)),
	)
	return msg
}

func (m Model) renderCountdownView() string {
	theme := m.theme
	elapsed := m.countdownNow.Sub(m.countdownStart)
	rem := m.cfg.Countdown - elapsed
	if rem < 0 {
		rem = 0
	}
	sec := int(math.Ceil(rem.Seconds() - 1e-6))
	if sec < 1 {
		sec = 1
	}

	header := m.renderSessionHeader(fmt.Sprintf("准备开始 · 节奏 %s", m.cfg.PatternLabel()), false)

	snap := engine.Snapshot{
		Phase:         engine.PhaseInhale,
		PhaseProgress: 0,
		StepDurations: m.cfg.StepDurations(),
	}
	pal := theme.PhaseColor(engine.PhaseInhale)
	boxH := ChooseSquareHeight(m.width, m.height)

	centerTop := lipgloss.NewStyle().Foreground(theme.MutedText).Render("放松双肩")
	centerNum := lipgloss.NewStyle().Foreground(pal.Glow).Bold(true).Render(fmt.Sprintf("  %d  ", sec))
	centerMeta := lipgloss.NewStyle().Foreground(pal.Main).Render("即将沿左侧吸气")

	compact := m.height <= 21
	sq := RenderSquare(SquareOptions{
		Height:        boxH,
		Snapshot:      snap,
		Theme:         theme,
		CenterTop:     centerTop,
		CenterSub:     centerNum,
		CenterMeta:    centerMeta,
		ShowLabels:    true,
		CompactLabels: compact,
	})

	progress := m.renderProgressSection(engine.Snapshot{
		TargetDuration:    m.cfg.TotalDuration,
		EffectiveDuration: m.cfg.EffectiveDuration(),
		TargetRemaining:   m.cfg.TotalDuration,
		OverallProgress:   0,
		CurrentCycle:      1,
		PlannedCycles:     m.cfg.PlannedCycles(),
	})

	footer := m.renderFooterHints([]keyHint{
		{"Space/Enter", "立即开始"},
		{"Esc", "返回设置"},
		{"q", "退出"},
	})

	if compact {
		return lipgloss.JoinVertical(lipgloss.Center, header, sq, progress, footer)
	}
	return lipgloss.JoinVertical(
		lipgloss.Center,
		header,
		"",
		sq,
		"",
		progress,
		"",
		footer,
	)
}

func (m Model) renderRunningView() string {
	snap := m.eng.Snapshot(m.lastNow)
	boxH := ChooseSquareHeight(m.width, m.height)
	compact := m.height <= 21

	cycleText := fmt.Sprintf("第 %d / %d 轮", snap.CurrentCycle, snap.PlannedCycles)
	if snap.Paused {
		cycleText = fmt.Sprintf("已暂停 · %s", cycleText)
	}
	header := m.renderSessionHeader(cycleText, snap.FinishingCycle && !snap.Paused)

	sq := RenderSquare(SquareOptions{
		Height:        boxH,
		Snapshot:      snap,
		Theme:         m.theme,
		ShowLabels:    true,
		CompactLabels: compact,
	})

	progress := m.renderProgressSection(snap)

	pauseLabel := "暂停"
	if snap.Paused {
		pauseLabel = "继续"
	}
	bellLabel := "提示音(关)"
	if m.cfg.Bell {
		bellLabel = "提示音(开)"
	}

	footer := m.renderFooterHints([]keyHint{
		{"Space", pauseLabel},
		{"r", "重置"},
		{"s", "设置"},
		{"b", bellLabel},
		{"t", "主题"},
		{"q", "退出"},
	})

	if compact {
		return lipgloss.JoinVertical(lipgloss.Center, header, sq, progress, footer)
	}
	return lipgloss.JoinVertical(
		lipgloss.Center,
		header,
		"",
		sq,
		"",
		progress,
		"",
		footer,
	)
}

func (m Model) renderCompletedView() string {
	theme := m.theme
	snap := m.eng.Snapshot(m.lastNow)

	badge := lipgloss.NewStyle().
		Foreground(theme.Success).
		Bold(true).
		Render("✦  呼 吸 训 练 完 成  ✦")

	quote := lipgloss.NewStyle().
		Foreground(theme.MutedText).
		Render("感受此刻呼吸的平稳与思绪的清澈")

	statRow := func(label, value string) string {
		l := lipgloss.NewStyle().Foreground(theme.MutedText).Render(label)
		v := lipgloss.NewStyle().Foreground(theme.PrimaryText).Bold(true).Render(value)
		gap := 30 - lipgloss.Width(l) - lipgloss.Width(v)
		if gap < 2 {
			gap = 2
		}
		return l + strings.Repeat(" ", gap) + v
	}

	stats := lipgloss.JoinVertical(
		lipgloss.Left,
		statRow("练习时长", config.FormatChineseDuration(snap.TotalElapsed)),
		statRow("完成轮次", fmt.Sprintf("%d 轮", snap.CompletedCycles)),
		statRow("呼吸节奏", m.cfg.PatternLabel()),
	)

	divider := lipgloss.NewStyle().
		Foreground(theme.DimEdge).
		Render(strings.Repeat("─", 30))

	cardContent := lipgloss.JoinVertical(
		lipgloss.Center,
		badge,
		"",
		quote,
		"",
		divider,
		"",
		stats,
	)

	card := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(theme.Accent).
		Padding(1, 3).
		Render(cardContent)

	cta := lipgloss.NewStyle().
		Foreground(theme.PrimaryText).
		Background(theme.PhaseColor(engine.PhaseInhale).Soft).
		Bold(true).
		Padding(0, 3).
		Render("↵  按 Enter 再练一次")

	footer := m.renderFooterHints([]keyHint{
		{"Enter", "再来一次"},
		{"s", "调整设置"},
		{"t", "主题"},
		{"q", "退出"},
	})

	return lipgloss.JoinVertical(
		lipgloss.Center,
		card,
		"",
		cta,
		"",
		footer,
	)
}

func (m Model) renderSessionHeader(rightMeta string, finishing bool) string {
	theme := m.theme
	brand := lipgloss.NewStyle().Foreground(theme.Accent).Bold(true).Render("◈ BREATHE")
	sep := lipgloss.NewStyle().Foreground(theme.DimEdge).Render("  ·  ")
	meta := lipgloss.NewStyle().Foreground(theme.MutedText).Render(rightMeta)

	line := brand + sep + meta
	if finishing {
		pill := lipgloss.NewStyle().
			Foreground(theme.PhaseColor(engine.PhaseHoldTop).Glow).
			Bold(true).
			Render("  ·  ✦ 温和收尾中")
		line += pill
	}
	return line
}

func (m Model) renderProgressSection(snap engine.Snapshot) string {
	theme := m.theme
	barW := 34
	if m.width < 56 {
		barW = 24
	}

	bar := renderGradientBar(barW, snap.OverallProgress, theme, snap.Phase)

	var leftStatus string
	if snap.FinishingCycle {
		leftStatus = lipgloss.NewStyle().
			Foreground(theme.PhaseColor(engine.PhaseHoldTop).Main).
			Bold(true).
			Render(fmt.Sprintf("完成本轮 · 余 %s", config.FormatClock(snap.CycleRemaining)))
	} else {
		leftStatus = lipgloss.NewStyle().
			Foreground(theme.PrimaryText).
			Render(fmt.Sprintf("剩余 %s", config.FormatClock(snap.TargetRemaining)))
	}

	rightStatus := lipgloss.NewStyle().
		Foreground(theme.MutedText).
		Render(fmt.Sprintf("已练 %s", config.FormatElapsedClock(snap.TotalElapsed)))

	sep := lipgloss.NewStyle().Foreground(theme.DimEdge).Render("   ·   ")
	statusLine := leftStatus + sep + rightStatus

	return lipgloss.JoinVertical(lipgloss.Center, bar, statusLine)
}

func renderGradientBar(width int, progress float64, theme Theme, activePhase engine.Phase) string {
	if width < 4 {
		width = 4
	}
	if progress < 0 {
		progress = 0
	}
	if progress > 1 {
		progress = 1
	}

	filled := int(math.Round(progress * float64(width)))
	if filled > width {
		filled = width
	}

	var sb strings.Builder
	if filled > 0 {
		c1 := theme.PhaseColor(engine.PhaseInhale).Main
		c2 := theme.PhaseColor(activePhase).Bright
		ramp := lipgloss.Blend1D(width, c1, c2)
		for i := 0; i < filled; i++ {
			col := c2
			if i < len(ramp) {
				col = ramp[i]
			}
			sb.WriteString(lipgloss.NewStyle().Foreground(col).Render("━"))
		}
	}
	if filled < width {
		empty := strings.Repeat("─", width-filled)
		sb.WriteString(lipgloss.NewStyle().Foreground(theme.DimEdge).Render(empty))
	}
	return sb.String()
}

func (m Model) renderFooterHints(hints []keyHint) string {
	theme := m.theme
	keyStyle := lipgloss.NewStyle().Foreground(theme.MutedText).Bold(true)
	descStyle := lipgloss.NewStyle().Foreground(theme.SubtleText)

	sepStr := "  ·  "
	if m.width < 76 {
		sepStr = " · "
	}
	sep := lipgloss.NewStyle().Foreground(theme.DimEdge).Render(sepStr)
	sepW := lipgloss.Width(sep)

	maxW := m.width - 4
	if maxW < 20 {
		maxW = 20
	}

	var lines []string
	var curLine strings.Builder
	curW := 0

	for _, h := range hints {
		item := keyStyle.Render(h.key) + " " + descStyle.Render(h.desc)
		itemW := lipgloss.Width(item)

		if curW == 0 {
			curLine.WriteString(item)
			curW = itemW
			continue
		}

		if curW+sepW+itemW <= maxW {
			curLine.WriteString(sep)
			curLine.WriteString(item)
			curW += sepW + itemW
		} else {
			lines = append(lines, curLine.String())
			curLine.Reset()
			curLine.WriteString(item)
			curW = itemW
		}
	}
	if curW > 0 {
		lines = append(lines, curLine.String())
	}

	return lipgloss.JoinVertical(lipgloss.Center, lines...)
}
