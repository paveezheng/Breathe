package config

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"
)

const (
	DefaultTotalDuration = 90 * time.Second
	DefaultStepDuration  = 5 * time.Second
	DefaultCountdown     = 3 * time.Second

	MinTotalDuration = 15 * time.Second
	MaxTotalDuration = 60 * time.Minute

	MinStepDuration = 2 * time.Second
	MaxStepDuration = 15 * time.Second

	TotalDurationIncrement = 15 * time.Second
	StepDurationIncrement  = 1 * time.Second
)

// Config holds all runtime settings for a breathing session.
type Config struct {
	TotalDuration    time.Duration
	StepDuration     time.Duration
	CustomPattern    [4]time.Duration
	UseCustomPattern bool
	Countdown        time.Duration
	GracefulFinish   bool
	AutoStart        bool
	Bell             bool
	ThemeName        string
}

// Default returns the standard Box Breathing configuration:
// 1.5 minutes total, 5 seconds per step, graceful cycle completion,
// opening on the start screen.
func Default() Config {
	return Config{
		TotalDuration:  DefaultTotalDuration,
		StepDuration:   DefaultStepDuration,
		Countdown:      DefaultCountdown,
		GracefulFinish: true,
		AutoStart:      false,
		Bell:           false,
		ThemeName:      "ocean",
	}
}

// StepDurations returns the duration for each of the 4 steps:
// [Inhale (left ↑), Hold (top →), Exhale (right ↓), Hold (bottom ←)].
func (c Config) StepDurations() [4]time.Duration {
	if c.UseCustomPattern {
		return c.CustomPattern
	}
	return [4]time.Duration{
		c.StepDuration,
		c.StepDuration,
		c.StepDuration,
		c.StepDuration,
	}
}

// CycleDuration returns the duration of one full 4-step breathing cycle.
func (c Config) CycleDuration() time.Duration {
	steps := c.StepDurations()
	return steps[0] + steps[1] + steps[2] + steps[3]
}

// PlannedCycles returns the number of full cycles needed to cover TotalDuration.
func (c Config) PlannedCycles() int {
	cycle := c.CycleDuration()
	if cycle <= 0 {
		return 1
	}
	n := int(math.Ceil(float64(c.TotalDuration) / float64(cycle)))
	if n < 1 {
		return 1
	}
	return n
}

// EffectiveDuration returns the actual total session duration.
// When GracefulFinish is true, it rounds up to complete the final cycle.
func (c Config) EffectiveDuration() time.Duration {
	if !c.GracefulFinish {
		return c.TotalDuration
	}
	return time.Duration(c.PlannedCycles()) * c.CycleDuration()
}

// PatternLabel returns a concise human-readable pattern string such as "5-5-5-5".
func (c Config) PatternLabel() string {
	steps := c.StepDurations()
	parts := make([]string, 4)
	for i, d := range steps {
		if d%time.Second == 0 {
			parts[i] = strconv.Itoa(int(d / time.Second))
		} else {
			parts[i] = fmt.Sprintf("%.1f", d.Seconds())
		}
	}
	return strings.Join(parts, "-")
}

// Validate checks that all configured durations are within sensible bounds.
func (c Config) Validate() error {
	if c.TotalDuration < 5*time.Second || c.TotalDuration > MaxTotalDuration {
		return fmt.Errorf("总时长需在 5s 到 %v 之间，当前为 %v", MaxTotalDuration, c.TotalDuration)
	}
	if c.UseCustomPattern {
		var total time.Duration
		for i, d := range c.CustomPattern {
			if d < 0 || d > 30*time.Second {
				return fmt.Errorf("第 %d 步时长需在 0s 到 30s 之间，当前为 %v", i+1, d)
			}
			total += d
		}
		if total <= 0 {
			return fmt.Errorf("四步呼吸模式至少需要一个大于 0 的步骤")
		}
	} else {
		if c.StepDuration < 1*time.Second || c.StepDuration > 30*time.Second {
			return fmt.Errorf("每步时长需在 1s 到 30s 之间，当前为 %v", c.StepDuration)
		}
	}
	if c.Countdown < 0 || c.Countdown > 10*time.Second {
		return fmt.Errorf("准备倒计时需在 0s 到 10s 之间")
	}
	return nil
}

// ParseDuration parses a user-supplied duration such as "1.5m", "90s", "2m30s".
// If bareSeconds is true, a plain number like "5" is interpreted as seconds.
func ParseDuration(raw string, bareSeconds bool) (time.Duration, error) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return 0, fmt.Errorf("时长不能为空")
	}
	if bareSeconds {
		if v, err := strconv.ParseFloat(s, 64); err == nil {
			if v < 0 {
				return 0, fmt.Errorf("时长不能为负数: %s", raw)
			}
			return time.Duration(math.Round(v * float64(time.Second))), nil
		}
	}
	d, err := time.ParseDuration(s)
	if err != nil {
		return 0, fmt.Errorf("无效时长 %q（示例: 1.5m、90s、5s）", raw)
	}
	if d < 0 {
		return 0, fmt.Errorf("时长不能为负数: %s", raw)
	}
	return d, nil
}

// ParsePattern parses a comma- or hyphen-separated 4-step pattern like "5,5,5,5" or "4-4-6-2".
func ParsePattern(raw string) ([4]time.Duration, error) {
	var out [4]time.Duration
	normalized := strings.ReplaceAll(strings.TrimSpace(raw), "-", ",")
	parts := strings.Split(normalized, ",")
	if len(parts) != 4 {
		return out, fmt.Errorf("呼吸节奏需要 4 个数值（吸气,屏息,呼气,屏息），例如 5,5,5,5")
	}
	for i, part := range parts {
		d, err := ParseDuration(part, true)
		if err != nil {
			return out, fmt.Errorf("第 %d 步解析失败: %w", i+1, err)
		}
		out[i] = d
	}
	return out, nil
}

// FormatClock formats a duration as MM:SS, rounding up partial seconds for countdown clarity.
func FormatClock(d time.Duration) string {
	if d < 0 {
		d = 0
	}
	secs := int(math.Ceil(d.Seconds() - 1e-6))
	if secs < 0 {
		secs = 0
	}
	return fmt.Sprintf("%02d:%02d", secs/60, secs%60)
}

// FormatElapsedClock formats an elapsed duration as MM:SS using standard rounding.
func FormatElapsedClock(d time.Duration) string {
	if d < 0 {
		d = 0
	}
	secs := int(math.Round(d.Seconds()))
	return fmt.Sprintf("%02d:%02d", secs/60, secs%60)
}

// FormatChineseDuration renders a friendly duration label such as "1分30秒" or "5秒".
func FormatChineseDuration(d time.Duration) string {
	if d < 0 {
		d = 0
	}
	totalSecs := int(math.Round(d.Seconds()))
	mins := totalSecs / 60
	secs := totalSecs % 60
	switch {
	case mins > 0 && secs > 0:
		return fmt.Sprintf("%d分%d秒", mins, secs)
	case mins > 0:
		return fmt.Sprintf("%d分钟", mins)
	default:
		return fmt.Sprintf("%d秒", secs)
	}
}
