package scheduler

import (
	"math/rand"
	"time"

	"linkedin-automation/internal/config"
)

// IsAllowedNow determines whether automation actions are allowed
// at the current time based on scheduling configuration.
func IsAllowedNow(cfg config.ScheduleConfig) bool {
	now := time.Now()

	if !cfg.BusinessHoursOnly {
		return true
	}

	hour := now.Hour()
	return hour >= cfg.StartHour && hour < cfg.EndHour
}

// Cooldown introduces a randomized pause between actions to simulate
// natural breaks and avoid bursty behavior.
func Cooldown(min, max time.Duration) {
	if min <= 0 || max <= 0 || max < min {
		return
	}

	delta := max - min
	wait := min + time.Duration(rand.Int63n(int64(delta)))
	time.Sleep(wait)
}

// RandomBreak simulates an occasional longer break, useful between
// batches of actions (e.g., after N profiles).
func RandomBreak(chancePercent int, min, max time.Duration) {
	if chancePercent <= 0 {
		return
	}

	if rand.Intn(100) < chancePercent {
		Cooldown(min, max)
	}
}
