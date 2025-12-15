package stealth

import (
	"math/rand"
	"time"
)

// HumanDelayDefault applies a small randomized delay
// to simulate human think time.
func HumanDelayDefault() {
	min := 300 * time.Millisecond
	max := 1200 * time.Millisecond

	delta := max - min
	wait := min + time.Duration(rand.Int63n(int64(delta)))
	time.Sleep(wait)
}
