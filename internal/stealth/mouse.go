package stealth

import (
	"math"
	"math/rand"
	"time"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/proto"
)

// MoveMouseNaturally moves the mouse cursor to a target position
// using a curved, multi-step path to mimic human movement.
//
// This implementation is compatible with the current Rod API.
func MoveMouseNaturally(page *rod.Page, targetX, targetY float64) {
	if page == nil {
		return
	}

	// Randomize number of micro-steps (human inconsistency)
	steps := rand.Intn(10) + 15 // 15–25 steps

	// Random control point for curve (Bezier-like)
	controlX := targetX + rand.Float64()*100 - 50
	controlY := targetY + rand.Float64()*100 - 50

	for i := 0; i <= steps; i++ {
		t := float64(i) / float64(steps)

		// Quadratic Bézier curve
		x := math.Pow(1-t, 2)*0 +
			2*(1-t)*t*controlX +
			math.Pow(t, 2)*targetX

		y := math.Pow(1-t, 2)*0 +
			2*(1-t)*t*controlY +
			math.Pow(t, 2)*targetY

		page.Mouse.MoveTo(proto.Point{
			X: x,
			Y: y,
		})

		// Small variable delay between micro-movements
		time.Sleep(time.Duration(rand.Intn(8)+4) * time.Millisecond)
	}

	// Slight overshoot and correction
	if rand.Intn(100) < 30 {
		page.Mouse.MoveTo(proto.Point{
			X: targetX + rand.Float64()*3 - 1.5,
			Y: targetY + rand.Float64()*3 - 1.5,
		})
		time.Sleep(15 * time.Millisecond)
		page.Mouse.MoveTo(proto.Point{
			X: targetX,
			Y: targetY,
		})
	}
}
