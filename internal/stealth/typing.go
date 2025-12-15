package stealth

import (
	"math/rand"
	"time"

	"github.com/go-rod/rod"
)

// TypeLikeHuman types text into a specific input element
// using variable delays and occasional typo corrections.
//
// This implementation is intentionally minimal and stable
// across Rod versions.
func TypeLikeHuman(el *rod.Element, text string) {
	if el == nil || text == "" {
		return
	}

	// Ensure element is focused
	el.MustClick()

	for _, ch := range text {
		// Type character
		el.Input(string(ch))

		// Human-like delay
		time.Sleep(randomKeyDelay())

		// Occasionally simulate a typo + correction
		if rand.Intn(100) < 4 { // ~4% chance
			// Backspace using control character
			el.Input("\b")
			time.Sleep(randomKeyDelay())
			el.Input(string(ch))
			time.Sleep(randomKeyDelay())
		}
	}
}

// randomKeyDelay returns a randomized delay between keystrokes.
func randomKeyDelay() time.Duration {
	// Typical human typing speed: 40–140ms
	return time.Duration(rand.Intn(100)+40) * time.Millisecond
}
