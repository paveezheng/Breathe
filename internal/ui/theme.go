package ui

import (
	"image/color"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/paveezheng/Breathe/internal/engine"
)

// PhasePalette holds the color ramp for one breathing phase.
type PhasePalette struct {
	TrailStart color.Color // softer tail of the active trail
	Main       color.Color // primary phase color
	Bright     color.Color // highlight near the moving orb
	Glow       color.Color // focal orb & pulse highlight
	Soft       color.Color // completed-edge gentle afterglow
}

// Theme defines the visual palette for the entire UI.
type Theme struct {
	ID          string
	Name        string
	Description string

	Phases [4]PhasePalette

	PrimaryText color.Color
	MutedText   color.Color
	SubtleText  color.Color
	DimEdge     color.Color
	TrackGuide  color.Color
	SurfaceBg   color.Color
	CardBorder  color.Color
	Accent      color.Color
	Warning     color.Color
	Success     color.Color
}

// PhaseColor returns the PhasePalette for a given breathing phase.
func (t Theme) PhaseColor(p engine.Phase) PhasePalette {
	if int(p) < 0 || int(p) >= len(t.Phases) {
		return t.Phases[0]
	}
	return t.Phases[p]
}

// ThemeNames lists all supported theme IDs in cycle order.
var ThemeNames = []string{"ocean", "forest", "twilight"}

// NextThemeName cycles to the next theme ID.
func NextThemeName(current string) string {
	cur := strings.ToLower(strings.TrimSpace(current))
	for i, name := range ThemeNames {
		if name == cur {
			return ThemeNames[(i+1)%len(ThemeNames)]
		}
	}
	return ThemeNames[0]
}

// ThemeByName returns an adaptive Theme tuned for dark or light terminal backgrounds.
func ThemeByName(name string, isDark bool) Theme {
	ld := lipgloss.LightDark(isDark)

	common := struct {
		primary color.Color
		muted   color.Color
		subtle  color.Color
		dimEdge color.Color
		guide   color.Color
		border  color.Color
		warn    color.Color
		success color.Color
	}{
		primary: ld(lipgloss.Color("#0F172A"), lipgloss.Color("#F1F5F9")),
		muted:   ld(lipgloss.Color("#475569"), lipgloss.Color("#94A3B8")),
		subtle:  ld(lipgloss.Color("#94A3B8"), lipgloss.Color("#64748B")),
		dimEdge: ld(lipgloss.Color("#CBD5E1"), lipgloss.Color("#334155")),
		guide:   ld(lipgloss.Color("#94A3B8"), lipgloss.Color("#475569")),
		border:  ld(lipgloss.Color("#CBD5E1"), lipgloss.Color("#334155")),
		warn:    ld(lipgloss.Color("#D97706"), lipgloss.Color("#FBBF24")),
		success: ld(lipgloss.Color("#059669"), lipgloss.Color("#34D399")),
	}

	switch strings.ToLower(strings.TrimSpace(name)) {
	case "forest":
		return Theme{
			ID:          "forest",
			Name:        "静谧森",
			Description: "青松 · 晨金 · 溪青 · 岚灰",
			Phases: [4]PhasePalette{
				// Inhale: fresh emerald
				{
					TrailStart: ld(lipgloss.Color("#6EE7B7"), lipgloss.Color("#065F46")),
					Main:       ld(lipgloss.Color("#059669"), lipgloss.Color("#34D399")),
					Bright:     ld(lipgloss.Color("#047857"), lipgloss.Color("#6EE7B7")),
					Glow:       ld(lipgloss.Color("#064E3B"), lipgloss.Color("#D1FAE5")),
					Soft:       ld(lipgloss.Color("#6EE7B7"), lipgloss.Color("#047857")),
				},
				// Hold Top: sunlit amber
				{
					TrailStart: ld(lipgloss.Color("#FDE68A"), lipgloss.Color("#78350F")),
					Main:       ld(lipgloss.Color("#D97706"), lipgloss.Color("#FBBF24")),
					Bright:     ld(lipgloss.Color("#B45309"), lipgloss.Color("#FDE68A")),
					Glow:       ld(lipgloss.Color("#78350F"), lipgloss.Color("#FEF9C3")),
					Soft:       ld(lipgloss.Color("#FCD34D"), lipgloss.Color("#92400E")),
				},
				// Exhale: calm teal
				{
					TrailStart: ld(lipgloss.Color("#99F6E4"), lipgloss.Color("#115E59")),
					Main:       ld(lipgloss.Color("#0D9488"), lipgloss.Color("#2DD4BF")),
					Bright:     ld(lipgloss.Color("#0F766E"), lipgloss.Color("#5EEAD4")),
					Glow:       ld(lipgloss.Color("#134E4A"), lipgloss.Color("#CCFBF1")),
					Soft:       ld(lipgloss.Color("#5EEAD4"), lipgloss.Color("#0F766E")),
				},
				// Hold Bottom: mist slate
				{
					TrailStart: ld(lipgloss.Color("#CBD5E1"), lipgloss.Color("#334155")),
					Main:       ld(lipgloss.Color("#475569"), lipgloss.Color("#94A3B8")),
					Bright:     ld(lipgloss.Color("#334155"), lipgloss.Color("#CBD5E1")),
					Glow:       ld(lipgloss.Color("#1E293B"), lipgloss.Color("#F1F5F9")),
					Soft:       ld(lipgloss.Color("#94A3B8"), lipgloss.Color("#475569")),
				},
			},
			PrimaryText: common.primary,
			MutedText:   common.muted,
			SubtleText:  common.subtle,
			DimEdge:     common.dimEdge,
			TrackGuide:  common.guide,
			CardBorder:  common.border,
			Accent:      ld(lipgloss.Color("#059669"), lipgloss.Color("#34D399")),
			Warning:     common.warn,
			Success:     common.success,
		}

	case "twilight":
		return Theme{
			ID:          "twilight",
			Name:        "暮光樱",
			Description: "朝霞 · 暖橙 · 暮紫 · 星蓝",
			Phases: [4]PhasePalette{
				// Inhale: soft rose
				{
					TrailStart: ld(lipgloss.Color("#FBCFE8"), lipgloss.Color("#831843")),
					Main:       ld(lipgloss.Color("#DB2777"), lipgloss.Color("#F472B6")),
					Bright:     ld(lipgloss.Color("#BE185D"), lipgloss.Color("#F9A8D4")),
					Glow:       ld(lipgloss.Color("#831843"), lipgloss.Color("#FCE7F3")),
					Soft:       ld(lipgloss.Color("#F9A8D4"), lipgloss.Color("#9D174D")),
				},
				// Hold Top: sunset peach
				{
					TrailStart: ld(lipgloss.Color("#FED7AA"), lipgloss.Color("#7C2D12")),
					Main:       ld(lipgloss.Color("#EA580C"), lipgloss.Color("#FB923C")),
					Bright:     ld(lipgloss.Color("#C2410C"), lipgloss.Color("#FDBA74")),
					Glow:       ld(lipgloss.Color("#7C2D12"), lipgloss.Color("#FFEDD5")),
					Soft:       ld(lipgloss.Color("#FDBA74"), lipgloss.Color("#9A3412")),
				},
				// Exhale: evening violet
				{
					TrailStart: ld(lipgloss.Color("#E9D5FF"), lipgloss.Color("#581C87")),
					Main:       ld(lipgloss.Color("#9333EA"), lipgloss.Color("#C084FC")),
					Bright:     ld(lipgloss.Color("#7E22CE"), lipgloss.Color("#D8B4FE")),
					Glow:       ld(lipgloss.Color("#581C87"), lipgloss.Color("#F3E8FF")),
					Soft:       ld(lipgloss.Color("#D8B4FE"), lipgloss.Color("#6B21A8")),
				},
				// Hold Bottom: starlight blue
				{
					TrailStart: ld(lipgloss.Color("#BFDBFE"), lipgloss.Color("#1E3A8A")),
					Main:       ld(lipgloss.Color("#2563EB"), lipgloss.Color("#60A5FA")),
					Bright:     ld(lipgloss.Color("#1D4ED8"), lipgloss.Color("#93C5FD")),
					Glow:       ld(lipgloss.Color("#1E3A8A"), lipgloss.Color("#DBEAFE")),
					Soft:       ld(lipgloss.Color("#93C5FD"), lipgloss.Color("#1D4ED8")),
				},
			},
			PrimaryText: common.primary,
			MutedText:   common.muted,
			SubtleText:  common.subtle,
			DimEdge:     common.dimEdge,
			TrackGuide:  common.guide,
			CardBorder:  common.border,
			Accent:      ld(lipgloss.Color("#DB2777"), lipgloss.Color("#F472B6")),
			Warning:     common.warn,
			Success:     common.success,
		}

	default: // "ocean"
		return Theme{
			ID:          "ocean",
			Name:        "深海青",
			Description: "澄青 · 暖金 · 靛蓝 · 静紫",
			Phases: [4]PhasePalette{
				// Inhale: sky cyan
				{
					TrailStart: ld(lipgloss.Color("#BAE6FD"), lipgloss.Color("#0C4A6E")),
					Main:       ld(lipgloss.Color("#0284C7"), lipgloss.Color("#38BDF8")),
					Bright:     ld(lipgloss.Color("#0369A1"), lipgloss.Color("#67E8F9")),
					Glow:       ld(lipgloss.Color("#0C4A6E"), lipgloss.Color("#CFFAFE")),
					Soft:       ld(lipgloss.Color("#7DD3FC"), lipgloss.Color("#0369A1")),
				},
				// Hold Top: serene gold
				{
					TrailStart: ld(lipgloss.Color("#FDE68A"), lipgloss.Color("#78350F")),
					Main:       ld(lipgloss.Color("#D97706"), lipgloss.Color("#FBBF24")),
					Bright:     ld(lipgloss.Color("#B45309"), lipgloss.Color("#FDE68A")),
					Glow:       ld(lipgloss.Color("#78350F"), lipgloss.Color("#FEF3C7")),
					Soft:       ld(lipgloss.Color("#FCD34D"), lipgloss.Color("#92400E")),
				},
				// Exhale: calm indigo
				{
					TrailStart: ld(lipgloss.Color("#C7D2FE"), lipgloss.Color("#312E81")),
					Main:       ld(lipgloss.Color("#4F46E5"), lipgloss.Color("#818CF8")),
					Bright:     ld(lipgloss.Color("#4338CA"), lipgloss.Color("#A5B4FC")),
					Glow:       ld(lipgloss.Color("#312E81"), lipgloss.Color("#E0E7FF")),
					Soft:       ld(lipgloss.Color("#A5B4FC"), lipgloss.Color("#3730A3")),
				},
				// Hold Bottom: quiet lavender
				{
					TrailStart: ld(lipgloss.Color("#DDD6FE"), lipgloss.Color("#4C1D95")),
					Main:       ld(lipgloss.Color("#7C3AED"), lipgloss.Color("#A78BFA")),
					Bright:     ld(lipgloss.Color("#6D28D9"), lipgloss.Color("#C4B5FD")),
					Glow:       ld(lipgloss.Color("#4C1D95"), lipgloss.Color("#EDE9FE")),
					Soft:       ld(lipgloss.Color("#C4B5FD"), lipgloss.Color("#5B21B6")),
				},
			},
			PrimaryText: common.primary,
			MutedText:   common.muted,
			SubtleText:  common.subtle,
			DimEdge:     common.dimEdge,
			TrackGuide:  common.guide,
			CardBorder:  common.border,
			Accent:      ld(lipgloss.Color("#0284C7"), lipgloss.Color("#38BDF8")),
			Warning:     common.warn,
			Success:     common.success,
		}
	}
}
