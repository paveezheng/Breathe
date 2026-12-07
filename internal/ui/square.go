package ui

import (
	"fmt"
	"image/color"
	"math"
	"strings"
	"time"

	"charm.land/lipgloss/v2"
	"github.com/paveezheng/Breathe/internal/engine"
)

type gridCell struct {
	ch    string
	fg    color.Color
	bold  bool
	faint bool
}

type point struct {
	r int
	c int
}

// SquareOptions controls how the Box Breathing visual square is rendered.
type SquareOptions struct {
	Height        int // Outer height in terminal rows (odd, >= 7). Width is 2*Height - 1.
	Snapshot      engine.Snapshot
	Theme         Theme
	PreviewMode   bool   // Static/ambient preview on the Start screen.
	CenterTop     string // Optional override for center main text (e.g., countdown "3").
	CenterSub     string // Optional override for center subtitle.
	CenterMeta    string // Optional override for center third line.
	ShowLabels    bool   // Show outer edge directional hints (↑吸气 / →屏息 / ↓呼气 / ←屏息).
	CompactLabels bool   // Omit blank spacer lines between top/bottom labels and the box.
}

// ChooseSquareHeight picks an aesthetically balanced odd row height for the given terminal size.
func ChooseSquareHeight(termW, termH int) int {
	// Reserve room for header, edge labels, progress bar, and footer.
	availH := termH - 13
	availByW := (termW - 30) / 2

	h := availH
	if availByW < h {
		h = availByW
	}
	if h > 13 {
		h = 13
	}
	if h < 7 {
		h = 7
	}
	if h%2 == 0 {
		h--
	}
	if h < 7 {
		h = 7
	}
	return h
}

// RenderSquare draws the aspect-ratio-corrected breathing square with glowing perimeter
// progress, directional side labels, and a calm centered focal display.
func RenderSquare(opts SquareOptions) string {
	h := opts.Height
	if h < 7 {
		h = 7
	}
	if h%2 == 0 {
		h++
	}
	// Terminal cells are roughly 2:1 (height:width), so W = 2*H - 1 yields a true visual square.
	w := 2*h - 1
	theme := opts.Theme
	snap := opts.Snapshot

	grid := make([][]gridCell, h)
	for r := 0; r < h; r++ {
		grid[r] = make([]gridCell, w)
		for c := 0; c < w; c++ {
			grid[r][c] = gridCell{ch: " "}
		}
	}

	// 1. Base inactive perimeter (subtle dotted frame + rounded corners).
	for c := 1; c < w-1; c++ {
		grid[0][c] = gridCell{ch: "┄", fg: theme.DimEdge}
		grid[h-1][c] = gridCell{ch: "┄", fg: theme.DimEdge}
	}
	for r := 1; r < h-1; r++ {
		grid[r][0] = gridCell{ch: "┆", fg: theme.DimEdge}
		grid[r][w-1] = gridCell{ch: "┆", fg: theme.DimEdge}
	}
	grid[0][0] = gridCell{ch: "╭", fg: theme.DimEdge}
	grid[0][w-1] = gridCell{ch: "╮", fg: theme.DimEdge}
	grid[h-1][w-1] = gridCell{ch: "╯", fg: theme.DimEdge}
	grid[h-1][0] = gridCell{ch: "╰", fg: theme.DimEdge}

	edges := buildSquareEdges(h, w)

	if opts.PreviewMode {
		// In preview mode, softly illuminate all four sides in their respective phase colors
		// with directional arrows at midpoints so users instantly grasp the 4-step path.
		for p := engine.PhaseInhale; p <= engine.PhaseHoldBottom; p++ {
			pal := theme.PhaseColor(p)
			pts := edges[p]
			for i, pt := range pts {
				ch := edgeChar(pt, h, w, false)
				grid[pt.r][pt.c] = gridCell{ch: ch, fg: pal.Main}
				if i == len(pts)/2 {
					grid[pt.r][pt.c] = gridCell{ch: p.Info().Arrow, fg: pal.Glow, bold: true}
				}
			}
		}
		// Highlight bottom-left start corner gently.
		grid[h-1][0] = gridCell{ch: "◉", fg: theme.PhaseColor(engine.PhaseInhale).Glow, bold: true}
	} else {
		// 2. Illuminate edges already completed in the current cycle with a gentle afterglow.
		for p := engine.PhaseInhale; p < snap.Phase; p++ {
			if snap.StepDurations[p] <= 0 {
				continue
			}
			pal := theme.PhaseColor(p)
			for _, pt := range edges[p] {
				grid[pt.r][pt.c] = gridCell{
					ch: edgeChar(pt, h, w, false),
					fg: pal.Soft,
				}
			}
		}

		// 3. Draw the active edge: subtle solid track ahead, CIELAB gradient heavy trail behind, glowing orb at head.
		activePts := edges[snap.Phase]
		pal := theme.PhaseColor(snap.Phase)

		// First draw subtle solid track along the full active edge.
		for _, pt := range activePts {
			grid[pt.r][pt.c] = gridCell{
				ch: edgeChar(pt, h, w, false),
				fg: theme.TrackGuide,
			}
		}

		headIdx := int(math.Round(snap.PhaseProgress * float64(len(activePts)-1)))
		if headIdx < 0 {
			headIdx = 0
		}
		if headIdx >= len(activePts) {
			headIdx = len(activePts) - 1
		}

		if headIdx > 0 {
			ramp := lipgloss.Blend1D(headIdx+1, pal.TrailStart, pal.Main, pal.Bright)
			for i := 0; i < headIdx; i++ {
				pt := activePts[i]
				fg := pal.Main
				if i < len(ramp) {
					fg = ramp[i]
				}
				grid[pt.r][pt.c] = gridCell{
					ch:   edgeChar(pt, h, w, true),
					fg:   fg,
					bold: i >= headIdx-3,
				}
			}
		}

		// Subtle corner pulse right after switching sides.
		if snap.TransitionPulse > 0.05 {
			startPt := activePts[0]
			grid[startPt.r][startPt.c] = gridCell{
				ch:   "◆",
				fg:   pal.Glow,
				bold: true,
			}
		}

		// Glowing orb at current position along the side.
		headPt := activePts[headIdx]
		orbChar := "◉"
		if snap.Paused {
			orbChar = "◎"
		}
		grid[headPt.r][headPt.c] = gridCell{
			ch:   orbChar,
			fg:   pal.Glow,
			bold: true,
		}
	}

	// 4. Build interior content block centered inside the square.
	innerW := w - 2
	innerH := h - 2
	interior := renderSquareInterior(innerW, innerH, opts)
	interiorLines := strings.Split(interior, "\n")

	// Assemble box lines row by row, combining left border, styled interior line, and right border.
	boxLines := make([]string, h)
	for r := 0; r < h; r++ {
		if r == 0 || r == h-1 {
			var sb strings.Builder
			for c := 0; c < w; c++ {
				sb.WriteString(renderCell(grid[r][c]))
			}
			boxLines[r] = sb.String()
			continue
		}

		leftCell := renderCell(grid[r][0])
		rightCell := renderCell(grid[r][w-1])
		innerLine := ""
		if r-1 < len(interiorLines) {
			innerLine = interiorLines[r-1]
		}
		innerLine = padCenterANSI(innerLine, innerW)
		boxLines[r] = leftCell + innerLine + rightCell
	}
	boxBlock := strings.Join(boxLines, "\n")

	if !opts.ShowLabels {
		return boxBlock
	}

	// 5. Attach directional labels around all four sides.
	steps := snap.StepDurations
	topLabel := renderHorizontalEdgeLabel(engine.PhaseHoldTop, steps[engine.PhaseHoldTop], snap, theme, opts.PreviewMode)
	bottomLabel := renderHorizontalEdgeLabel(engine.PhaseHoldBottom, steps[engine.PhaseHoldBottom], snap, theme, opts.PreviewMode)
	leftLabel := renderVerticalEdgeLabel(engine.PhaseInhale, steps[engine.PhaseInhale], snap, theme, opts.PreviewMode, true)
	rightLabel := renderVerticalEdgeLabel(engine.PhaseExhale, steps[engine.PhaseExhale], snap, theme, opts.PreviewMode, false)

	sideW := 8
	leftCol := lipgloss.Place(sideW, h, lipgloss.Right, lipgloss.Center, leftLabel)
	rightCol := lipgloss.Place(sideW, h, lipgloss.Left, lipgloss.Center, rightLabel)

	middleRow := lipgloss.JoinHorizontal(lipgloss.Center, leftCol, "  ", boxBlock, "  ", rightCol)
	totalW := lipgloss.Width(middleRow)

	topRow := lipgloss.PlaceHorizontal(totalW, lipgloss.Center, topLabel)
	bottomRow := lipgloss.PlaceHorizontal(totalW, lipgloss.Center, bottomLabel)

	if opts.CompactLabels {
		return lipgloss.JoinVertical(lipgloss.Center, topRow, middleRow, bottomRow)
	}
	return lipgloss.JoinVertical(lipgloss.Center, topRow, "", middleRow, "", bottomRow)
}

func renderSquareInterior(innerW, innerH int, opts SquareOptions) string {
	theme := opts.Theme
	snap := opts.Snapshot

	var lines []string

	if opts.CenterTop != "" || opts.CenterSub != "" || opts.CenterMeta != "" {
		if opts.CenterTop != "" {
			lines = append(lines, opts.CenterTop)
		}
		if opts.CenterSub != "" {
			if len(lines) > 0 && innerH >= 7 {
				lines = append(lines, "")
			}
			lines = append(lines, opts.CenterSub)
		}
		if opts.CenterMeta != "" {
			lines = append(lines, opts.CenterMeta)
		}
		block := strings.Join(lines, "\n")
		return lipgloss.Place(innerW, innerH, lipgloss.Center, lipgloss.Center, block)
	}

	pal := theme.PhaseColor(snap.Phase)
	info := snap.Phase.Info()

	// Breathing lung-expansion aura line.
	aura := renderBreathAura(innerW, snap, pal, theme)

	// Main phase title.
	titleText := info.Title
	titleColor := pal.Glow
	if snap.Paused {
		titleText = "已 暂 停"
		titleColor = theme.Warning
	}
	title := lipgloss.NewStyle().
		Foreground(titleColor).
		Bold(true).
		Render(titleText)

	// Calm countdown readout.
	countText := formatStepRemaining(snap.PhaseRemaining, snap.PhaseDuration)
	if snap.Paused {
		if innerW >= 14 {
			countText = "按 Space 继续"
		} else {
			countText = "Space 继续"
		}
	}
	countdown := lipgloss.NewStyle().
		Foreground(theme.PrimaryText).
		Bold(!snap.Paused).
		Render(countText)

	// Subtle directional subtitle.
	sub := lipgloss.NewStyle().
		Foreground(theme.MutedText).
		Render(fmt.Sprintf("%s %s", info.Arrow, info.English))

	if innerH >= 9 {
		lines = []string{
			aura,
			"",
			title,
			sub,
			"",
			countdown,
		}
	} else if innerH >= 7 {
		lines = []string{
			aura,
			"",
			title,
			countdown,
			sub,
		}
	} else {
		lines = []string{
			title,
			countdown,
			sub,
		}
	}

	block := strings.Join(lines, "\n")
	return lipgloss.Place(innerW, innerH, lipgloss.Center, lipgloss.Center, block)
}

// renderBreathAura creates a calm expanding/contracting center bar synchronized with breathing.
func renderBreathAura(innerW int, snap engine.Snapshot, pal PhasePalette, theme Theme) string {
	maxSpan := innerW - 6
	if maxSpan < 5 {
		maxSpan = 5
	}
	if maxSpan > 15 {
		maxSpan = 15
	}
	if maxSpan%2 == 0 {
		maxSpan--
	}

	var openness float64
	switch snap.Phase {
	case engine.PhaseInhale:
		// Smooth ease-in-out expansion 0.15 -> 1.0
		openness = 0.15 + 0.85*smoothStep(snap.PhaseProgress)
	case engine.PhaseHoldTop:
		// Gentle breathing fullness with tiny calm pulse
		openness = 0.94 + 0.06*math.Sin(snap.PhaseProgress*math.Pi*2)
	case engine.PhaseExhale:
		// Smooth release 1.0 -> 0.15
		openness = 1.0 - 0.85*smoothStep(snap.PhaseProgress)
	default:
		// Quiet resting center
		openness = 0.18 + 0.04*math.Sin(snap.PhaseProgress*math.Pi)
	}

	filled := int(math.Round(openness * float64(maxSpan)))
	if filled < 1 {
		filled = 1
	}
	if filled%2 == 0 {
		if filled < maxSpan {
			filled++
		} else {
			filled--
		}
	}
	if filled < 1 {
		filled = 1
	}

	padEach := (maxSpan - filled) / 2
	leftPad := strings.Repeat("·", padEach)
	rightPad := strings.Repeat("·", padEach)

	core := strings.Repeat("━", filled)
	if filled == 1 {
		core = "◆"
	}

	padStyle := lipgloss.NewStyle().Foreground(theme.DimEdge)
	coreColor := pal.Main
	if snap.Paused {
		coreColor = theme.MutedText
	}
	coreStyle := lipgloss.NewStyle().Foreground(coreColor).Bold(true)

	return padStyle.Render(leftPad) + coreStyle.Render(core) + padStyle.Render(rightPad)
}

func renderHorizontalEdgeLabel(phase engine.Phase, dur time.Duration, snap engine.Snapshot, theme Theme, preview bool) string {
	info := phase.Info()
	pal := theme.PhaseColor(phase)
	durText := formatCompactSeconds(dur)
	label := fmt.Sprintf("%s %s · %s", info.Arrow, info.EdgeName, durText)

	if preview {
		return lipgloss.NewStyle().Foreground(pal.Main).Render(label)
	}
	if snap.Phase == phase && !snap.Paused {
		return lipgloss.NewStyle().Foreground(pal.Glow).Bold(true).Render(label)
	}
	if phase < snap.Phase {
		return lipgloss.NewStyle().Foreground(pal.Soft).Render(label)
	}
	return lipgloss.NewStyle().Foreground(theme.SubtleText).Render(label)
}

func renderVerticalEdgeLabel(phase engine.Phase, dur time.Duration, snap engine.Snapshot, theme Theme, preview bool, alignRight bool) string {
	info := phase.Info()
	pal := theme.PhaseColor(phase)
	line1 := fmt.Sprintf("%s %s", info.Arrow, info.EdgeName)
	line2 := formatCompactSeconds(dur)

	var s1, s2 lipgloss.Style
	switch {
	case preview:
		s1 = lipgloss.NewStyle().Foreground(pal.Main)
		s2 = lipgloss.NewStyle().Foreground(theme.SubtleText)
	case snap.Phase == phase && !snap.Paused:
		s1 = lipgloss.NewStyle().Foreground(pal.Glow).Bold(true)
		s2 = lipgloss.NewStyle().Foreground(pal.Main)
	case phase < snap.Phase:
		s1 = lipgloss.NewStyle().Foreground(pal.Soft)
		s2 = lipgloss.NewStyle().Foreground(theme.SubtleText)
	default:
		s1 = lipgloss.NewStyle().Foreground(theme.SubtleText)
		s2 = lipgloss.NewStyle().Foreground(theme.DimEdge)
	}

	align := lipgloss.Left
	if alignRight {
		align = lipgloss.Right
	}
	return lipgloss.JoinVertical(align, s1.Render(line1), s2.Render(line2))
}

// buildSquareEdges produces the ordered perimeter coordinates for all four phases:
// 0: Left (bottom -> top), 1: Top (left -> right), 2: Right (top -> bottom), 3: Bottom (right -> left).
func buildSquareEdges(h, w int) [4][]point {
	var edges [4][]point

	// PhaseInhale: left side going UP (h-1, 0) -> (0, 0)
	left := make([]point, 0, h)
	for r := h - 1; r >= 0; r-- {
		left = append(left, point{r: r, c: 0})
	}
	edges[engine.PhaseInhale] = left

	// PhaseHoldTop: top side going RIGHT (0, 0) -> (0, w-1)
	top := make([]point, 0, w)
	for c := 0; c < w; c++ {
		top = append(top, point{r: 0, c: c})
	}
	edges[engine.PhaseHoldTop] = top

	// PhaseExhale: right side going DOWN (0, w-1) -> (h-1, w-1)
	right := make([]point, 0, h)
	for r := 0; r < h; r++ {
		right = append(right, point{r: r, c: w - 1})
	}
	edges[engine.PhaseExhale] = right

	// PhaseHoldBottom: bottom side going LEFT (h-1, w-1) -> (h-1, 0)
	bottom := make([]point, 0, w)
	for c := w - 1; c >= 0; c-- {
		bottom = append(bottom, point{r: h - 1, c: c})
	}
	edges[engine.PhaseHoldBottom] = bottom

	return edges
}

func edgeChar(pt point, h, w int, heavy bool) string {
	switch {
	case pt.r == 0 && pt.c == 0:
		return "╭"
	case pt.r == 0 && pt.c == w-1:
		return "╮"
	case pt.r == h-1 && pt.c == w-1:
		return "╯"
	case pt.r == h-1 && pt.c == 0:
		return "╰"
	case pt.r == 0 || pt.r == h-1:
		if heavy {
			return "━"
		}
		return "─"
	default:
		if heavy {
			return "┃"
		}
		return "│"
	}
}

func renderCell(cell gridCell) string {
	if cell.ch == " " && cell.fg == nil {
		return " "
	}
	s := lipgloss.NewStyle()
	if cell.fg != nil {
		s = s.Foreground(cell.fg)
	}
	if cell.bold {
		s = s.Bold(true)
	}
	if cell.faint {
		s = s.Faint(true)
	}
	return s.Render(cell.ch)
}

func padCenterANSI(line string, width int) string {
	w := lipgloss.Width(line)
	if w >= width {
		return line
	}
	left := (width - w) / 2
	right := width - w - left
	return strings.Repeat(" ", left) + line + strings.Repeat(" ", right)
}

func formatStepRemaining(rem, total time.Duration) string {
	if rem < 0 {
		rem = 0
	}
	// If step duration is a clean whole number of seconds, show calm integer countdown (5s -> 1s).
	if total > 0 && total%time.Second == 0 {
		secs := int(math.Ceil(rem.Seconds() - 1e-6))
		if secs < 1 && rem > 0 {
			secs = 1
		}
		return fmt.Sprintf("%d 秒", secs)
	}
	return fmt.Sprintf("%.1f 秒", rem.Seconds())
}

func formatCompactSeconds(d time.Duration) string {
	if d <= 0 {
		return "跳过"
	}
	if d%time.Second == 0 {
		return fmt.Sprintf("%ds", int(d/time.Second))
	}
	return fmt.Sprintf("%.1fs", d.Seconds())
}

func smoothStep(t float64) float64 {
	if t <= 0 {
		return 0
	}
	if t >= 1 {
		return 1
	}
	return t * t * (3 - 2*t)
}
