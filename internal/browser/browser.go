package browser

import (
	"errors"
	"fmt"
	"time"

	"linkedin-automation/internal/config"
)

/*
Package browser contains a lightweight Browser wrapper for the scaffold.

This scaffold intentionally does not require heavy browser automation libraries
(like Rod or chromedp). Instead, it provides small types that mimic the API
surface the main application will expect. Replace or extend this package with
a real driver implementation later.
*/

// Browser represents an abstract browser instance used by the app.
type Browser struct {
	Rod *Rod // placeholder for a real browser driver (rod.Chrome)
	Cfg *config.Config
}

// Rod is a minimal stand-in for the real Rod object used in the PoC main.
// It provides MustPage and Close methods used by the orchestration code.
type Rod struct {
	closed bool
}

// Page is a lightweight placeholder for a real page/tab object.
type Page struct {
	// future: store context, id, etc.
}

// New initializes a Browser using the provided configuration.
// In a full implementation this would launch a real browser process.
func New(cfg *config.Config) (*Browser, error) {
	if cfg == nil {
		return nil, errors.New("config is required")
	}

	// In a real implementation, launch Rod here with options from cfg.Browser.
	rod := &Rod{closed: false}

	return &Browser{
		Rod: rod,
		Cfg: cfg,
	}, nil
}

// Close closes the underlying browser driver.
func (b *Browser) Close() error {
	if b == nil || b.Rod == nil {
		return nil
	}
	return b.Rod.Close()
}

// MustPage returns a placeholder Page. The name mirrors Rod's MustPage for
// convenience in the higher-level orchestration code.
func (r *Rod) MustPage() *Page {
	// In a real driver, this would create/open a new tab and return a wrapper.
	return &Page{}
}

// Close closes the placeholder Rod driver.
func (r *Rod) Close() error {
	if r == nil {
		return nil
	}
	if r.closed {
		return nil
	}
	// simulate shutdown latency
	time.Sleep(50 * time.Millisecond)
	r.closed = true
	return nil
}

// String implements fmt.Stringer for debug purposes.
func (p *Page) String() string {
	return fmt.Sprintf("<placeholder-page@%p>", p)
}