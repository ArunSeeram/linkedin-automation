package stealth

import "github.com/go-rod/rod"

// ScrollNaturally simulates a simple human-like scroll action.
// This is intentionally minimal for PoC purposes.
func ScrollNaturally(page *rod.Page) {
	if page == nil {
		return
	}

	// Scroll down smoothly in multiple steps
	page.Mouse.Scroll(0, 400, 5)
}
