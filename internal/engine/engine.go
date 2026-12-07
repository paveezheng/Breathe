package engine

import (
	"time"

	"github.com/paveezheng/Breathe/internal/config"
)

// Phase represents one of the four sides of the Box Breathing square.
type Phase int

const (
	// PhaseInhale walks up the left edge: bottom-left -> top-left.
	PhaseInhale Phase = iota
	// PhaseHoldTop walks right along the top edge: top-left -> top-right.
	PhaseHoldTop
	// PhaseExhale walks down the right edge: top-right -> bottom-right.
	PhaseExhale
	// PhaseHoldBottom walks left along the bottom edge: bottom-right -> bottom-left.
	PhaseHoldBottom
)

const transitionPulseWindow = 320 * time.Millisecond

// PhaseInfo carries display labels and guidance for a phase.
type PhaseInfo struct {
	Phase    Phase
	Title    string
	English  string
	Arrow    string
	Hint     string
	EdgeName string
}

// Info returns metadata for the phase.
func (p Phase) Info() PhaseInfo {
	switch p {
	case PhaseInhale:
		return PhaseInfo{
			Phase:    PhaseInhale,
			Title:    "吸  气",
			English:  "INHALE",
			Arrow:    "↑",
			Hint:     "沿左侧向上 · 缓缓吸气",
			EdgeName: "吸气",
		}
	case PhaseHoldTop:
		return PhaseInfo{
			Phase:    PhaseHoldTop,
			Title:    "屏  息",
			English:  "HOLD",
			Arrow:    "→",
			Hint:     "沿顶部向右 · 轻稳屏息",
			EdgeName: "屏息",
		}
	case PhaseExhale:
		return PhaseInfo{
			Phase:    PhaseExhale,
			Title:    "呼  气",
			English:  "EXHALE",
			Arrow:    "↓",
			Hint:     "沿右侧向下 · 慢慢呼气",
			EdgeName: "呼气",
		}
	default:
		return PhaseInfo{
			Phase:    PhaseHoldBottom,
			Title:    "屏  息",
			English:  "HOLD",
			Arrow:    "←",
			Hint:     "沿底部向左 · 平静屏息",
			EdgeName: "屏息",
		}
	}
}

// TickResult reports discrete events that occurred during an Advance call.
type TickResult struct {
	PhaseChanged     bool
	CycleCompleted   bool
	SessionCompleted bool
}

// Snapshot is an immutable view of the engine's current state for rendering.
type Snapshot struct {
	Phase              Phase
	PhaseDuration      time.Duration
	PhaseElapsed       time.Duration
	PhaseRemaining     time.Duration
	PhaseProgress      float64
	StepDurations      [4]time.Duration
	TotalElapsed       time.Duration
	TargetDuration     time.Duration
	EffectiveDuration  time.Duration
	TargetRemaining    time.Duration
	CycleRemaining     time.Duration
	OverallProgress    float64
	CompletedCycles    int
	CurrentCycle       int
	PlannedCycles      int
	FinishingCycle     bool
	Paused             bool
	Done               bool
	TransitionPulse    float64
}

// Engine drives the 4-step breathing state machine using real elapsed time.
type Engine struct {
	cfg             config.Config
	steps           [4]time.Duration
	firstPhase      Phase
	phase           Phase
	phaseElapsed    time.Duration
	elapsed         time.Duration
	completedCycles int
	finishingCycle  bool
	paused          bool
	done            bool
	started         bool
	lastTick        time.Time
	lastTransition  time.Time
}

// New creates a ready-to-start Engine for the given configuration.
func New(cfg config.Config) *Engine {
	steps := cfg.StepDurations()
	first := firstActivePhase(steps)
	return &Engine{
		cfg:        cfg,
		steps:      steps,
		firstPhase: first,
		phase:      first,
	}
}

// Start begins or resets the session clock at the provided timestamp.
func (e *Engine) Start(now time.Time) {
	e.steps = e.cfg.StepDurations()
	e.firstPhase = firstActivePhase(e.steps)
	e.phase = e.firstPhase
	e.phaseElapsed = 0
	e.elapsed = 0
	e.completedCycles = 0
	e.finishingCycle = false
	e.paused = false
	e.done = false
	e.started = true
	e.lastTick = now
	e.lastTransition = now
}

// TogglePause switches between paused and running states, freezing the timer while paused.
func (e *Engine) TogglePause(now time.Time) bool {
	if e.done || !e.started {
		return e.paused
	}
	if e.paused {
		e.paused = false
		e.lastTick = now
	} else {
		e.Advance(now)
		e.paused = true
	}
	return e.paused
}

// SetPaused explicitly sets pause state.
func (e *Engine) SetPaused(paused bool, now time.Time) {
	if e.paused != paused {
		e.TogglePause(now)
	}
}

// Advance steps the timer forward to now, returning discrete transition events.
func (e *Engine) Advance(now time.Time) TickResult {
	var res TickResult
	if !e.started || e.paused || e.done {
		return res
	}
	if e.lastTick.IsZero() {
		e.lastTick = now
		return res
	}

	dt := now.Sub(e.lastTick)
	e.lastTick = now
	if dt <= 0 {
		return res
	}

	if !e.cfg.GracefulFinish {
		remTotal := e.cfg.TotalDuration - e.elapsed
		if remTotal <= 0 {
			e.done = true
			res.SessionCompleted = true
			return res
		}
		if dt >= remTotal {
			dt = remTotal
		}
	}

	remaining := dt
	for remaining > 0 && !e.done {
		stepDur := e.steps[e.phase]
		if stepDur <= 0 {
			next, wrapped := nextActivePhase(e.phase, e.steps)
			e.phase = next
			e.phaseElapsed = 0
			if wrapped {
				e.completedCycles++
				res.CycleCompleted = true
				if e.cfg.GracefulFinish && e.elapsed >= e.cfg.TotalDuration {
					e.done = true
					res.SessionCompleted = true
					break
				}
			}
			continue
		}

		need := stepDur - e.phaseElapsed
		if remaining < need {
			e.phaseElapsed += remaining
			e.elapsed += remaining
			remaining = 0
			break
		}

		// Finish current phase cleanly.
		e.elapsed += need
		remaining -= need
		e.phaseElapsed = 0

		next, wrapped := nextActivePhase(e.phase, e.steps)
		if wrapped {
			e.completedCycles++
			res.CycleCompleted = true
			if e.cfg.GracefulFinish && e.elapsed >= e.cfg.TotalDuration {
				e.done = true
				e.finishingCycle = false
				e.phase = PhaseHoldBottom
				e.phaseElapsed = e.steps[PhaseHoldBottom]
				res.SessionCompleted = true
				break
			}
		}

		if !e.cfg.GracefulFinish && e.elapsed >= e.cfg.TotalDuration {
			e.done = true
			res.SessionCompleted = true
			break
		}

		e.phase = next
		e.lastTransition = now.Add(-remaining)
		res.PhaseChanged = true
	}

	if !e.done {
		if !e.cfg.GracefulFinish && e.elapsed >= e.cfg.TotalDuration {
			e.done = true
			res.SessionCompleted = true
		} else if e.cfg.GracefulFinish && e.elapsed >= e.cfg.TotalDuration {
			e.finishingCycle = true
		}
	}

	return res
}

// Snapshot computes an immutable render snapshot at timestamp now.
func (e *Engine) Snapshot(now time.Time) Snapshot {
	stepDur := e.steps[e.phase]
	phaseRem := stepDur - e.phaseElapsed
	if phaseRem < 0 {
		phaseRem = 0
	}

	phaseProg := 0.0
	if stepDur > 0 {
		phaseProg = clamp01(float64(e.phaseElapsed) / float64(stepDur))
	}
	if e.done {
		phaseProg = 1.0
		phaseRem = 0
	}

	targetRem := e.cfg.TotalDuration - e.elapsed
	if targetRem < 0 {
		targetRem = 0
	}

	cycleRem := e.remainingInCurrentCycle()
	if e.done {
		cycleRem = 0
	}

	effDur := e.cfg.EffectiveDuration()
	overallProg := 0.0
	if effDur > 0 {
		overallProg = clamp01(float64(e.elapsed) / float64(effDur))
	}
	if e.done {
		overallProg = 1.0
	}

	planned := e.cfg.PlannedCycles()
	curCycle := e.completedCycles + 1
	if e.done {
		curCycle = e.completedCycles
	}
	if curCycle < 1 {
		curCycle = 1
	}

	pulse := 0.0
	if e.started && !e.paused && !e.done && !e.lastTransition.IsZero() {
		since := now.Sub(e.lastTransition)
		if since >= 0 && since < transitionPulseWindow {
			pulse = 1.0 - float64(since)/float64(transitionPulseWindow)
		}
	}

	return Snapshot{
		Phase:             e.phase,
		PhaseDuration:     stepDur,
		PhaseElapsed:      e.phaseElapsed,
		PhaseRemaining:    phaseRem,
		PhaseProgress:     phaseProg,
		StepDurations:     e.steps,
		TotalElapsed:      e.elapsed,
		TargetDuration:    e.cfg.TotalDuration,
		EffectiveDuration: effDur,
		TargetRemaining:   targetRem,
		CycleRemaining:    cycleRem,
		OverallProgress:   overallProg,
		CompletedCycles:   e.completedCycles,
		CurrentCycle:      curCycle,
		PlannedCycles:     planned,
		FinishingCycle:    e.finishingCycle,
		Paused:            e.paused,
		Done:              e.done,
		TransitionPulse:   pulse,
	}
}

func (e *Engine) remainingInCurrentCycle() time.Duration {
	if e.done {
		return 0
	}
	rem := e.steps[e.phase] - e.phaseElapsed
	if rem < 0 {
		rem = 0
	}
	for p := e.phase + 1; p <= PhaseHoldBottom; p++ {
		if e.steps[p] > 0 {
			rem += e.steps[p]
		}
	}
	return rem
}

func firstActivePhase(steps [4]time.Duration) Phase {
	for i := 0; i < 4; i++ {
		if steps[i] > 0 {
			return Phase(i)
		}
	}
	return PhaseInhale
}

func nextActivePhase(cur Phase, steps [4]time.Duration) (Phase, bool) {
	for offset := 1; offset <= 4; offset++ {
		idx := (int(cur) + offset) % 4
		wrapped := int(cur)+offset >= 4
		if steps[idx] > 0 {
			return Phase(idx), wrapped
		}
	}
	return cur, true
}

func clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}
