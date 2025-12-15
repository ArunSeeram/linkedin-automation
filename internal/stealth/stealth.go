package stealth

import (
	"errors"
	"fmt"
	"math"
	"math/rand"
	"time"

	"linkedin-automation/internal/config"
)

/*
Package stealth provides small, reusable helpers to simulate human-like
browser interactions in a controllable, testable way.

The implementations are intentionally minimal and driver-agnostic: instead of
talking directly to a browser automation library, functions operate against
small interfaces (Typer, Mover, Scroller). This makes the helpers easy to
unit-test and to adapt to any automation backend (rod, chromedp, puppeteer, etc.)

Usage examples (conceptual):

  // Type text into a page using your driver's API
  typeImpl := &MyTyper{ page: page }
  stealth.TypeLike(typeImpl, "Hello world", cfg.Stealth)

  // Move mouse using your driver's API
  mover := &MyMover{ page: page }
  stealth.MoveMouse(mover, 100, 200, 400, 300, cfg.Stealth)

  // Scroll naturally
  scroller := &MyScroller{ page: page }
  stealth.ScrollNatural(scroller, 800, cfg.Stealth)
*/

// Typer is a minimal interface representing something that can type and
// perform a backspace. Implement this with your page driver.
type Typer interface {
	Type(r rune) error // type a single rune/character
	Backspace() error   // send a backspace/delete key
}

// Mover is a minimal interface representing a mouse mover.
type Mover interface {
	MoveTo(x, y int) error // move mouse to x,y (screen or viewport coords)
}

// Scroller represents an object that can perform relative scrolls.
type Scroller interface {
	ScrollBy(delta int) error // scroll by delta pixels (positive => down)
}

func init() {
	// seed math/rand for non-crypto randomness used in timings and offsets
	rand.Seed(time.Now().UnixNano())
}

// HumanDelay sleeps for a randomized duration between cfg.MinDelay and
// cfg.MaxDelay to simulate human think-time. When cfg.EnableHumanDelays is
// false the function returns immediately.
func HumanDelay(cfg config.StealthConfig) {
	if !cfg.EnableHumanDelays {
		return
	}
	min := cfg.MinDelay
	max := cfg.MaxDelay
	if min <= 0 {
		min = 50 * time.Millisecond
	}
	if max <= min {
		max = min + 200*time.Millisecond
	}
	sleep := randomDurationBetween(min, max)
	time.Sleep(sleep)
}

// TypeLike types the provided text via the Typer interface using variable
// per-character delays. It will occasionally insert a small typo and correct
// it (with Backspace) to mimic human mistakes.
//
// Parameters:
//  - t: the Typer implementation (driver-specific)
//  - text: the string to type
//  - cfg: stealth configuration controlling delay ranges
//
// Returns an error if the Typer callback fails.
func TypeLike(t Typer, text string, cfg config.StealthConfig) error {
	if t == nil {
		return errors.New("TypeLike: Typer is nil")
	}

	// character delay bounds
	min := cfg.MinDelay
	max := cfg.MaxDelay
	if min <= 0 {
		min = 40 * time.Millisecond
	}
	if max <= min {
		max = min + 300*time.Millisecond
	}

	// small probability of a typo per char
	const typoProb = 0.04
	for _, r := range text {
		// random short delay before each character
		time.Sleep(randomDurationBetween(min, max))

		// decide whether to typo
		if rand.Float64() < typoProb && isTypableRune(r) {
			// pick a nearby random rune as mistake
			wrong := randomNearbyRune(r)
			if err := t.Type(wrong); err != nil {
				return fmt.Errorf("TypeLike: typing wrong rune: %w", err)
			}
			// short pause, then correct
			time.Sleep(time.Duration(float64(min) * 0.6))
			if err := t.Backspace(); err != nil {
				return fmt.Errorf("TypeLike: backspace failed: %w", err)
			}
			// small pause before typing correct rune
			time.Sleep(time.Duration(float64(min) * 0.4))
		}

		if err := t.Type(r); err != nil {
			return fmt.Errorf("TypeLike: typing rune: %w", err)
		}
	}

	return nil
}

// MoveMouse moves the mouse from (fromX, fromY) to (toX, toY) using a
// small curved path. It generates a quadratic Bezier curve with one control
// point and samples it into steps. For each step it calls mover.MoveTo.
//
// The function tries to emulate small overshoot and micro-corrections by
// adding minor noise to intermediate points.
func MoveMouse(mover Mover, fromX, fromY, toX, toY int, cfg config.StealthConfig) error {
	if mover == nil {
		return errors.New("MoveMouse: Mover is nil")
	}

	dx := float64(toX - fromX)
	dy := float64(toY - fromY)
	dist := math.Hypot(dx, dy)
	// number of samples scales with distance but kept within bounds
	steps := int(math.Min(math.Max(dist/6.0, 8), 60))

	// choose a control point that creates a gentle curve
	// control point is perpendicular to line with some random offset
	midX := float64(fromX) + dx*0.5
	midY := float64(fromY) + dy*0.5
	perpX := -dy
	perpY := dx
	// normalize perp and scale by a small random factor
	norm := math.Hypot(perpX, perpY)
	if norm == 0 {
		norm = 1
	}
	perpX /= norm
	perpY /= norm
	offset := (rand.Float64()*0.6 + 0.2) * dist * (randChoiceFloat(-1, 1))
	ctrlX := midX + perpX*offset
	ctrlY := midY + perpY*offset

	// generate and perform steps along quadratic Bezier p(t) = (1-t)^2 p0 + 2(1-t)t c + t^2 p1
	for i := 1; i <= steps; i++ {
		t := float64(i) / float64(steps)
		x := quadBezier(float64(fromX), ctrlX, float64(toX), t)
		y := quadBezier(float64(fromY), ctrlY, float64(toY), t)

		// add micro-noise to emulate hand jitter
		jitter := (rand.Float64()*2 - 1) * (1.0 + dist/200.0)
		x += jitter
		y += jitter * 0.6

		if err := mover.MoveTo(int(math.Round(x)), int(math.Round(y))); err != nil {
			return fmt.Errorf("MoveMouse: MoveTo failed at step %d: %w", i, err)
		}

		// short variable sleep between moves
		stepMin := time.Duration(6+rand.Intn(8)) * time.Millisecond
		stepMax := time.Duration(12+rand.Intn(20)) * time.Millisecond
		time.Sleep(randomDurationBetween(stepMin, stepMax))
	}

	// final nudge to exact destination
	if err := mover.MoveTo(toX, toY); err != nil {
		return fmt.Errorf("MoveMouse: final MoveTo failed: %w", err)
	}

	return nil
}

// ScrollNatural scrolls by total pixels in a natural pattern, splitting the
// movement across multiple increments with acceleration/deceleration.
func ScrollNatural(sc Scroller, total int, cfg config.StealthConfig) error {
	if sc == nil {
		return errors.New("ScrollNatural: Scroller is nil")
	}
	absTotal := total
	if absTotal < 0 {
		absTotal = -absTotal
	}
	if absTotal == 0 {
		return nil
	}

	// determine number of steps based on magnitude
	steps := int(math.Min(20, math.Max(4, float64(absTotal)/80.0)))
	// easing: accelerate then decelerate using sine easing
	for i := 0; i < steps; i++ {
		t := float64(i) / float64(steps-1)
		// sine ease in-out: 0..1
		ease := 0.5 - 0.5*math.Cos(math.Pi*t)
		// portion of total for this step
		stepTarget := int(math.Round(ease * float64(total)))
		var prevTarget int
		if i == 0 {
			prevTarget = 0
		} else {
			prevTarget = int(math.Round((0.5 - 0.5*math.Cos(math.Pi*float64(i-1)/float64(steps-1))) * float64(total)))
		}
		delta := stepTarget - prevTarget
		if delta == 0 {
			// ensure progress
			if total > 0 {
				delta = 1
			} else {
				delta = -1
			}
		}

		if err := sc.ScrollBy(delta); err != nil {
			return fmt.Errorf("ScrollNatural: ScrollBy failed at step %d: %w", i, err)
		}

		// variable sleep between scroll increments
		min := 10 * time.Millisecond
		max := 40 * time.Millisecond
		time.Sleep(randomDurationBetween(min, max))
	}

	return nil
}

// ----------------- Helper utilities -----------------

// randomDurationBetween returns a uniformly random duration between min and max.
func randomDurationBetween(min, max time.Duration) time.Duration {
	if max <= min {
		return min
	}
	diff := max - min
	return min + time.Duration(rand.Int63n(int64(diff)))
}

// quadBezier evaluates a quadratic Bezier curve at parameter t.
func quadBezier(p0, c, p1, t float64) float64 {
	oneMinusT := 1 - t
	return oneMinusT*oneMinusT*p0 + 2*oneMinusT*t*c + t*t*p1
}

// isTypableRune returns true for simple printable runes we will simulate typing.
func isTypableRune(r rune) bool {
	if r >= 32 && r <= 126 {
		return true
	}
	// allow basic unicode letters/numbers
	if r >= '¡' && r <= 'ÿ' {
		return true
	}
	return false
}

// randomNearbyRune returns a rune near the provided rune. For letters it picks
// a neighbouring letter; for digits a neighbouring digit; otherwise returns 'x'.
func randomNearbyRune(r rune) rune {
	// letters a-z or A-Z
	switch {
	case r >= 'a' && r <= 'z':
		offset := rand.Intn(3) - 1 // -1,0,1
		return rune(clampInt(int(r)+offset, int('a'), int('z')))
	case r >= 'A' && r <= 'Z':
		offset := rand.Intn(3) - 1
		return rune(clampInt(int(r)+offset, int('A'), int('Z')))
	case r >= '0' && r <= '9':
		offset := rand.Intn(3) - 1
		return rune(clampInt(int(r)+offset, int('0'), int('9')))
	default:
		choices := []rune{'e', 'r', 't', 's', 'n', 'o'}
		return choices[rand.Intn(len(choices))]
	}
}

func clampInt(x, lo, hi int) int {
	if x < lo {
		return lo
	}
	if x > hi {
		return hi
	}
	return x
}

// randChoiceFloat returns either a or b with equal probability.
func randChoiceFloat(a, b float64) float64 {
	if rand.Intn(2) == 0 {
		return a
	}
	return b
}