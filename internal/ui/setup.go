package ui

import (
	"fmt"
	"strings"
	"time"

	"charm.land/lipgloss/v2"
	"github.com/paveezheng/Breathe/internal/config"
	"github.com/paveezheng/Breathe/internal/engine"
)

type setupField int

const (
	fieldTotalDuration setupField = iota
	fieldStepDuration
	fieldTheme
	fieldBell
	fieldCount
)

func (m *Model) adjustSetupField(delta int) {
	switch m.setupCursor {
	case fieldTotalDuration:
		step := config.TotalDurationIncrement // 15s
		if m.cfg.TotalDuration >= 5*time.Minute || (delta < 0 && m.cfg.TotalDuration > 5*time.Minute) {
			step = 30 * time.Second
		}
		next := m.cfg.TotalDuration + time.Duration(delta)*step
		if next < config.MinTotalDuration {
			next = config.MinTotalDuration
		}
		if next > config.MaxTotalDuration {
			next = config.MaxTotalDuration
		}
		m.cfg.TotalDuration = next

	case fieldStepDuration:
		// Primary experience is unified step duration; adjusting switches back from custom pattern if active.
		if m.cfg.UseCustomPattern {
			m.cfg.UseCustomPattern = false
		}
		next := m.cfg.StepDuration + time.Duration(delta)*config.StepDurationIncrement
		if next < config.MinStepDuration {
			next = config.MinStepDuration
		}
		if next > config.MaxStepDuration {
			next = config.MaxStepDuration
		}
		m.cfg.StepDuration = next

	case fieldTheme:
		if delta > 0 {
			m.cfg.ThemeName = NextThemeName(m.cfg.ThemeName)
		} else if delta < 0 {
			// Cycle backwards through ThemeNames.
			idx := 0
			for i, name := range ThemeNames {
				if name == m.cfg.ThemeName {
					idx = i
					break
				}
			}
			idx = (idx - 1 + len(ThemeNames)) % len(ThemeNames)
			m.cfg.ThemeName = ThemeNames[idx]
		}
		m.refreshTheme()

	case fieldBell:
		if delta != 0 {
			m.cfg.Bell = !m.cfg.Bell
		}
	}
}

func (m Model) renderSetupView() string {
	theme := m.theme

	// Brand header.
	brand := lipgloss.NewStyle().
		Foreground(theme.Accent).
		Bold(true).
		Render("◈  B R E A T H E")
	subtitle := lipgloss.NewStyle().
		Foreground(theme.MutedText).
		Render("四步方块呼吸法 · 专注与平静")
	header := lipgloss.JoinVertical(lipgloss.Center, brand, subtitle)

	// Build preview square with current configured step durations.
	previewSnap := engine.Snapshot{
		StepDurations: m.cfg.StepDurations(),
	}
	previewH := 7
	if m.height >= 30 && m.width >= 88 {
		previewH = 9
	}

	centerTitle := lipgloss.NewStyle().
		Foreground(theme.PrimaryText).
		Bold(true).
		Render("方块呼吸")
	centerPattern := lipgloss.NewStyle().
		Foreground(theme.Accent).
		Bold(true).
		Render(m.cfg.PatternLabel())
	centerMeta := ""
	if previewH >= 9 {
		centerMeta = lipgloss.NewStyle().
			Foreground(theme.SubtleText).
			Render("四边循环")
	}

	previewSquare := RenderSquare(SquareOptions{
		Height:      previewH,
		Snapshot:    previewSnap,
		Theme:       theme,
		PreviewMode: true,
		CenterTop:   centerTitle,
		CenterSub:   centerPattern,
		CenterMeta:  centerMeta,
		ShowLabels:  true,
	})

	// Settings card.
	settingsCard := m.renderSettingsCard()

	// Primary CTA button.
	cta := lipgloss.NewStyle().
		Foreground(theme.PrimaryText).
		Background(theme.PhaseColor(engine.PhaseInhale).Soft).
		Bold(true).
		Padding(0, 3).
		Render("↵  按 Enter 开始呼吸训练")

	// Footer hints.
	footer := m.renderFooterHints([]keyHint{
		{"↑/↓", "选择"},
		{"←/→", "调整"},
		{"Enter", "开始"},
		{"t", "主题"},
		{"q", "退出"},
	})

	var body string
	// Use side-by-side layout on standard & wide terminals (>= 78 cols) so 80x24 fits cleanly.
	if m.width >= 78 {
		gap := "   "
		if m.width >= 96 {
			gap = "     "
		}
		mainRow := lipgloss.JoinHorizontal(lipgloss.Center, previewSquare, gap, settingsCard)
		body = lipgloss.JoinVertical(
			lipgloss.Center,
			header,
			"",
			mainRow,
			"",
			cta,
			"",
			footer,
		)
	} else if m.height >= 29 {
		body = lipgloss.JoinVertical(
			lipgloss.Center,
			header,
			"",
			previewSquare,
			"",
			settingsCard,
			"",
			cta,
			"",
			footer,
		)
	} else {
		// Compact narrow-and-short terminal fallback: focus cleanly on header + settings + CTA.
		if m.height <= 20 {
			body = lipgloss.JoinVertical(
				lipgloss.Center,
				header,
				settingsCard,
				cta,
				footer,
			)
		} else {
			body = lipgloss.JoinVertical(
				lipgloss.Center,
				header,
				"",
				settingsCard,
				"",
				cta,
				"",
				footer,
			)
		}
	}

	return body
}

func (m Model) renderSettingsCard() string {
	theme := m.theme
	cardInnerW := 34
	compact := m.height <= 21

	title := lipgloss.NewStyle().
		Foreground(theme.PrimaryText).
		Bold(true).
		Render("训练配置")

	// Format row values.
	totalVal := config.FormatChineseDuration(m.cfg.TotalDuration)
	stepVal := fmt.Sprintf("%d 秒 / 步", int(m.cfg.StepDuration/time.Second))
	if m.cfg.UseCustomPattern {
		stepVal = fmt.Sprintf("自定义 %s", m.cfg.PatternLabel())
	}
	themeVal := theme.Name
	bellVal := "关闭"
	if m.cfg.Bell {
		bellVal = "开启"
	}

	rows := []struct {
		field setupField
		label string
		value string
	}{
		{fieldTotalDuration, "总时长", totalVal},
		{fieldStepDuration, "每步时长", stepVal},
		{fieldTheme, "视觉主题", themeVal},
		{fieldBell, "换步提示音", bellVal},
	}

	renderedRows := make([]string, 0, len(rows))
	for _, r := range rows {
		active := m.setupCursor == r.field
		renderedRows = append(renderedRows, renderSettingRow(r.label, r.value, active, cardInnerW, theme))
	}

	// Live cycle summary explaining graceful finish transparently.
	cycleSec := config.FormatChineseDuration(m.cfg.CycleDuration())
	planned := m.cfg.PlannedCycles()
	eff := m.cfg.EffectiveDuration()
	var summaryLine, guideLine string
	if m.cfg.GracefulFinish && eff > m.cfg.TotalDuration {
		summaryLine = fmt.Sprintf("每轮 %s · 共 %d 轮 (%s)", cycleSec, planned, config.FormatChineseDuration(eff))
		guideLine = "到点后温和完成本轮再结束"
	} else if m.cfg.GracefulFinish {
		summaryLine = fmt.Sprintf("每轮 %s · 恰好完成 %d 轮", cycleSec, planned)
		guideLine = "心中想象正方形 · 随光点走完四边"
	} else {
		summaryLine = fmt.Sprintf("每轮 %s · 总计 %s", cycleSec, config.FormatChineseDuration(m.cfg.TotalDuration))
		guideLine = "严格按总时长结束"
	}

	divider := lipgloss.NewStyle().
		Foreground(theme.DimEdge).
		Render(strings.Repeat("─", cardInnerW))

	summary := lipgloss.NewStyle().
		Foreground(theme.MutedText).
		Width(cardInnerW).
		Align(lipgloss.Center).
		Render(summaryLine)

	guide := lipgloss.NewStyle().
		Foreground(theme.SubtleText).
		Width(cardInnerW).
		Align(lipgloss.Center).
		Render(guideLine)

	var content string
	padV := 1
	if compact {
		padV = 0
		content = lipgloss.JoinVertical(
			lipgloss.Left,
			title,
			strings.Join(renderedRows, "\n"),
			divider,
			summary,
		)
	} else {
		content = lipgloss.JoinVertical(
			lipgloss.Left,
			title,
			"",
			strings.Join(renderedRows, "\n"),
			"",
			divider,
			summary,
			guide,
		)
	}

	return lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(theme.CardBorder).
		Padding(padV, 2).
		Render(content)
}

func renderSettingRow(label, value string, active bool, width int, theme Theme) string {
	pointer := "  "
	labelStyle := lipgloss.NewStyle().Foreground(theme.MutedText)
	valStyle := lipgloss.NewStyle().Foreground(theme.PrimaryText)
	arrowStyle := lipgloss.NewStyle().Foreground(theme.SubtleText)

	if active {
		pointer = lipgloss.NewStyle().Foreground(theme.Accent).Bold(true).Render("▸ ")
		labelStyle = lipgloss.NewStyle().Foreground(theme.PrimaryText).Bold(true)
		valStyle = lipgloss.NewStyle().Foreground(theme.Accent).Bold(true)
		arrowStyle = lipgloss.NewStyle().Foreground(theme.Accent)
	}

	left := pointer + labelStyle.Render(label)
	right := arrowStyle.Render("◀ ") + valStyle.Render(value) + arrowStyle.Render(" ▶")

	gap := width - lipgloss.Width(left) - lipgloss.Width(right)
	if gap < 1 {
		gap = 1
	}
	return left + strings.Repeat(" ", gap) + right
}
