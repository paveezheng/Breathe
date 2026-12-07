package config

import (
	"testing"
	"time"
)

func TestDefaultConfig(t *testing.T) {
	cfg := Default()
	if cfg.TotalDuration != 90*time.Second {
		t.Fatalf("expected default total 90s, got %v", cfg.TotalDuration)
	}
	if cfg.StepDuration != 5*time.Second {
		t.Fatalf("expected default step 5s, got %v", cfg.StepDuration)
	}
	if !cfg.GracefulFinish {
		t.Fatalf("expected GracefulFinish default true")
	}
	if cfg.AutoStart {
		t.Fatalf("expected AutoStart default false")
	}
	if cfg.CycleDuration() != 20*time.Second {
		t.Fatalf("expected cycle 20s, got %v", cfg.CycleDuration())
	}
	if cfg.PlannedCycles() != 5 {
		t.Fatalf("expected 5 planned cycles for 90s/20s, got %d", cfg.PlannedCycles())
	}
	if cfg.EffectiveDuration() != 100*time.Second {
		t.Fatalf("expected effective duration 100s, got %v", cfg.EffectiveDuration())
	}
	if err := cfg.Validate(); err != nil {
		t.Fatalf("default config should be valid: %v", err)
	}
}

func TestParseDurationAndPattern(t *testing.T) {
	d, err := ParseDuration("1.5m", false)
	if err != nil || d != 90*time.Second {
		t.Fatalf("expected 90s, got %v (err=%v)", d, err)
	}

	d, err = ParseDuration("5", true)
	if err != nil || d != 5*time.Second {
		t.Fatalf("expected 5s, got %v (err=%v)", d, err)
	}

	pat, err := ParsePattern("4,5,6,3")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := [4]time.Duration{4 * time.Second, 5 * time.Second, 6 * time.Second, 3 * time.Second}
	if pat != want {
		t.Fatalf("expected %v, got %v", want, pat)
	}

	if _, err := ParsePattern("4,4,4"); err == nil {
		t.Fatalf("expected error for 3-element pattern")
	}
}

func TestFormatHelpers(t *testing.T) {
	if got := FormatChineseDuration(90 * time.Second); got != "1分30秒" {
		t.Fatalf("got %q, want 1分30秒", got)
	}
	if got := FormatChineseDuration(120 * time.Second); got != "2分钟" {
		t.Fatalf("got %q, want 2分钟", got)
	}
	if got := FormatClock(90 * time.Second); got != "01:30" {
		t.Fatalf("got %q, want 01:30", got)
	}
	if got := FormatClock(100 * time.Millisecond); got != "00:01" {
		t.Fatalf("got %q, want 00:01", got)
	}
}
