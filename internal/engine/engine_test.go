package engine

import (
	"testing"
	"time"

	"github.com/paveezheng/Breathe/internal/config"
)

func TestFourStepCycleOrder(t *testing.T) {
	cfg := config.Default() // 90s total, 5s per step, graceful finish (5 cycles = 100s)
	eng := New(cfg)
	t0 := time.Date(2026, 12, 7, 18, 0, 0, 0, time.UTC)
	eng.Start(t0)

	// Start in PhaseInhale (left edge ↑)
	snap := eng.Snapshot(t0)
	if snap.Phase != PhaseInhale || snap.CurrentCycle != 1 {
		t.Fatalf("expected PhaseInhale cycle 1, got %v cycle %d", snap.Phase, snap.CurrentCycle)
	}

	// Halfway through inhale (2.5s)
	res := eng.Advance(t0.Add(2500 * time.Millisecond))
	if res.PhaseChanged || res.CycleCompleted || res.SessionCompleted {
		t.Fatalf("unexpected transition mid-phase: %+v", res)
	}
	snap = eng.Snapshot(t0.Add(2500 * time.Millisecond))
	if snap.Phase != PhaseInhale || snap.PhaseProgress != 0.5 {
		t.Fatalf("expected progress 0.5, got phase=%v prog=%v", snap.Phase, snap.PhaseProgress)
	}

	// Step into HoldTop (5s)
	res = eng.Advance(t0.Add(5 * time.Second))
	if !res.PhaseChanged || res.CycleCompleted {
		t.Fatalf("expected phase change at 5s: %+v", res)
	}
	if eng.Snapshot(t0.Add(5*time.Second)).Phase != PhaseHoldTop {
		t.Fatalf("expected PhaseHoldTop at 5s")
	}

	// Step into Exhale (10s)
	res = eng.Advance(t0.Add(10 * time.Second))
	if !res.PhaseChanged || eng.Snapshot(t0.Add(10*time.Second)).Phase != PhaseExhale {
		t.Fatalf("expected PhaseExhale at 10s")
	}

	// Step into HoldBottom (15s)
	res = eng.Advance(t0.Add(15 * time.Second))
	if !res.PhaseChanged || eng.Snapshot(t0.Add(15*time.Second)).Phase != PhaseHoldBottom {
		t.Fatalf("expected PhaseHoldBottom at 15s")
	}

	// Complete cycle 1 (20s) -> back to Inhale
	res = eng.Advance(t0.Add(20 * time.Second))
	if !res.PhaseChanged || !res.CycleCompleted || res.SessionCompleted {
		t.Fatalf("expected cycle 1 completion at 20s: %+v", res)
	}
	snap = eng.Snapshot(t0.Add(20 * time.Second))
	if snap.Phase != PhaseInhale || snap.CompletedCycles != 1 || snap.CurrentCycle != 2 {
		t.Fatalf("unexpected state at 20s: %+v", snap)
	}
}

func TestGracefulFinishCompletesCurrentCycle(t *testing.T) {
	cfg := config.Default() // 90s target, 20s/cycle => 4.5 cycles => finishes at 100s (5 full cycles)
	eng := New(cfg)
	t0 := time.Date(2026, 12, 7, 18, 0, 0, 0, time.UTC)
	eng.Start(t0)

	// Advance in 500ms increments up to 90s
	cur := t0
	for i := 0; i < 180; i++ {
		cur = cur.Add(500 * time.Millisecond)
		res := eng.Advance(cur)
		if res.SessionCompleted {
			t.Fatalf("should not complete before finishing cycle 5 (at %v)", cur.Sub(t0))
		}
	}

	snap := eng.Snapshot(cur)
	if snap.Done {
		t.Fatalf("expected not done at 90s during graceful finish")
	}
	if !snap.FinishingCycle {
		t.Fatalf("expected FinishingCycle=true at 90s")
	}
	if snap.Phase != PhaseExhale || snap.CompletedCycles != 4 {
		t.Fatalf("at 90s expected PhaseExhale & 4 completed cycles, got phase=%v cycles=%d", snap.Phase, snap.CompletedCycles)
	}
	if snap.CycleRemaining != 10*time.Second {
		t.Fatalf("at 90s expected 10s left in cycle 5, got %v", snap.CycleRemaining)
	}

	// Advance 9.5s more (99.5s) -> still finishing HoldBottom
	cur = cur.Add(9500 * time.Millisecond)
	eng.Advance(cur)
	if eng.Snapshot(cur).Done {
		t.Fatalf("expected still running at 99.5s")
	}

	// Final 0.6s -> crosses 100s, finishes cycle 5 cleanly without starting cycle 6
	cur = cur.Add(600 * time.Millisecond)
	res := eng.Advance(cur)
	if !res.CycleCompleted || !res.SessionCompleted {
		t.Fatalf("expected cycle & session completion at 100s: %+v", res)
	}
	snap = eng.Snapshot(cur)
	if !snap.Done || snap.CompletedCycles != 5 || snap.TotalElapsed != 100*time.Second {
		t.Fatalf("unexpected final snapshot: %+v", snap)
	}
}

func TestExactMultipleGracefulFinishDoesNotAddExtraCycle(t *testing.T) {
	cfg := config.Default()
	cfg.TotalDuration = 40 * time.Second // exactly 2 cycles of 20s
	eng := New(cfg)
	t0 := time.Date(2026, 12, 7, 18, 0, 0, 0, time.UTC)
	eng.Start(t0)

	// Jump slightly past 40s (40.05s) simulating frame jitter
	res := eng.Advance(t0.Add(40*time.Second + 50*time.Millisecond))
	if !res.SessionCompleted {
		t.Fatalf("expected completion at exact cycle boundary")
	}
	snap := eng.Snapshot(t0.Add(40*time.Second + 50*time.Millisecond))
	if snap.CompletedCycles != 2 || snap.TotalElapsed != 40*time.Second {
		t.Fatalf("expected 2 cycles & 40s elapsed, got cycles=%d elapsed=%v", snap.CompletedCycles, snap.TotalElapsed)
	}
}

func TestPauseFreezesTimer(t *testing.T) {
	cfg := config.Default()
	eng := New(cfg)
	t0 := time.Date(2026, 12, 7, 18, 0, 0, 0, time.UTC)
	eng.Start(t0)

	eng.Advance(t0.Add(3 * time.Second))
	eng.TogglePause(t0.Add(3 * time.Second))

	// 10 seconds pass while paused
	eng.Advance(t0.Add(13 * time.Second))
	snap := eng.Snapshot(t0.Add(13 * time.Second))
	if !snap.Paused || snap.TotalElapsed != 3*time.Second {
		t.Fatalf("timer should remain frozen at 3s while paused: %+v", snap)
	}

	// Resume at t+13s, advance 2s to t+15s -> total elapsed should be 5s (HoldTop)
	eng.TogglePause(t0.Add(13 * time.Second))
	res := eng.Advance(t0.Add(15 * time.Second))
	if !res.PhaseChanged {
		t.Fatalf("expected transition to HoldTop after 2s resumed")
	}
	snap = eng.Snapshot(t0.Add(15 * time.Second))
	if snap.Phase != PhaseHoldTop || snap.TotalElapsed != 5*time.Second {
		t.Fatalf("expected HoldTop at 5s total, got %+v", snap)
	}
}

func TestStrictFinish(t *testing.T) {
	cfg := config.Default()
	cfg.GracefulFinish = false
	cfg.TotalDuration = 25 * time.Second
	eng := New(cfg)
	t0 := time.Date(2026, 12, 7, 18, 0, 0, 0, time.UTC)
	eng.Start(t0)

	res := eng.Advance(t0.Add(26 * time.Second))
	if !res.SessionCompleted {
		t.Fatalf("expected strict session completion")
	}
	snap := eng.Snapshot(t0.Add(26 * time.Second))
	if !snap.Done || snap.TotalElapsed != 25*time.Second {
		t.Fatalf("expected strict stop at 25s, got %+v", snap)
	}
}

func TestCustomPatternWithZeroStep(t *testing.T) {
	cfg := config.Default()
	cfg.UseCustomPattern = true
	cfg.CustomPattern = [4]time.Duration{4 * time.Second, 7 * time.Second, 8 * time.Second, 0}
	cfg.TotalDuration = 19 * time.Second
	eng := New(cfg)
	t0 := time.Date(2026, 12, 7, 18, 0, 0, 0, time.UTC)
	eng.Start(t0)

	eng.Advance(t0.Add(4 * time.Second))
	if eng.Snapshot(t0.Add(4*time.Second)).Phase != PhaseHoldTop {
		t.Fatalf("expected PhaseHoldTop at 4s")
	}
	eng.Advance(t0.Add(11 * time.Second))
	if eng.Snapshot(t0.Add(11*time.Second)).Phase != PhaseExhale {
		t.Fatalf("expected PhaseExhale at 11s")
	}
	// After 19s (4+7+8), zero-duration HoldBottom is skipped and cycle 1 finishes!
	res := eng.Advance(t0.Add(19 * time.Second))
	if !res.CycleCompleted || !res.SessionCompleted {
		t.Fatalf("expected cycle & session completion at 19s: %+v", res)
	}
}
