package stealth

import "github.com/go-rod/rod"

// ApplyFingerprintMask applies basic, educational browser fingerprint
// modifications to reduce obvious automation signals.
//
// NOTE: This is a proof-of-concept. It demonstrates intent and structure,
// not full evasion of real-world detection systems.
func ApplyFingerprintMask(page *rod.Page) error {
	if page == nil {
		return nil
	}

	// Disable navigator.webdriver
	page.MustEval(`
		Object.defineProperty(navigator, 'webdriver', {
			get: () => undefined
		});
	`)

	// Mock plugins length (common bot signal)
	page.MustEval(`
		Object.defineProperty(navigator, 'plugins', {
			get: () => [1, 2, 3, 4, 5]
		});
	`)

	// Mock languages
	page.MustEval(`
		Object.defineProperty(navigator, 'languages', {
			get: () => ['en-US', 'en']
		});
	`)

	return nil
}
