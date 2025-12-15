package config

import (
	"encoding/json"
	"errors"
	"os"
	"strings"
	"time"
)

/*
Package config provides application configuration loading and validation.

Load will attempt to read a JSON file pointed to by the CONFIG_PATH env var
(default "config.json") and then apply environment variable overrides.
If no file is present it returns a sensible default configuration.
*/

// Config is the top-level configuration struct for the application.
type Config struct {
	Logging  LoggingConfig  `json:"logging"`
	Browser  BrowserConfig  `json:"browser"`
	Schedule ScheduleConfig `json:"schedule"`
	Storage  StorageConfig  `json:"storage"`
	Search   SearchConfig   `json:"search"`
	Stealth  StealthConfig  `json:"stealth"`
}

// LoggingConfig contains logging-specific settings.
type LoggingConfig struct {
	Level string `json:"level"` // debug|info|warn|error
}

// BrowserConfig contains browser-launch settings.
type BrowserConfig struct {
	Headless  bool   `json:"headless"`
	UserAgent string `json:"user_agent"`
	Viewport  struct {
		Width  int `json:"width"`
		Height int `json:"height"`
	} `json:"viewport"`
	TimeoutSeconds int `json:"timeout_seconds"`
}

// ScheduleConfig contains activity scheduling constraints.
type ScheduleConfig struct {
	BusinessHoursOnly bool `json:"business_hours_only"`
	StartHour         int  `json:"start_hour"`
	EndHour           int  `json:"end_hour"`
}

// StorageConfig contains persistence settings.
type StorageConfig struct {
	Type     string `json:"type"`      // "sqlite" or "json"
	Location string `json:"location"`  // path to file/db
}

// SearchConfig contains search/collection settings.
type SearchConfig struct {
	MaxProfiles int `json:"max_profiles"`
}

// StealthConfig contains stealth-related toggles and timings.
type StealthConfig struct {
	EnableHumanDelays bool          `json:"enable_human_delays"`
	MinDelay          time.Duration `json:"min_delay_ms"`
	MaxDelay          time.Duration `json:"max_delay_ms"`
}

// Load reads configuration from a JSON file (CONFIG_PATH env) and environment
// variable overrides, falling back to sensible defaults.
//
// NOTE: This loader is intentionally minimal and JSON-only for the scaffold.
// You can extend it to support YAML, env parsing libraries, and strict validation.
func Load() (*Config, error) {
	cfg := defaultConfig()

	path := os.Getenv("CONFIG_PATH")
	if path == "" {
		path = "config.json"
	}

	// If config file exists, load and merge
	if _, err := os.Stat(path); err == nil {
		f, err := os.Open(path)
		if err != nil {
			return nil, err
		}
		defer f.Close()

		dec := json.NewDecoder(f)
		if err := dec.Decode(&cfg); err != nil {
			return nil, err
		}
	}

	// Simple environment overrides (examples)
	if v := os.Getenv("LOG_LEVEL"); v != "" {
		cfg.Logging.Level = v
	}
	if v := os.Getenv("BROWSER_HEADLESS"); strings.ToLower(v) == "false" {
		cfg.Browser.Headless = false
	}
	if v := os.Getenv("STORAGE_LOCATION"); v != "" {
		cfg.Storage.Location = v
	}

	// Basic validation
	if cfg.Logging.Level == "" {
		return nil, errors.New("logging.level cannot be empty")
	}
	if cfg.Browser.Viewport.Width <= 0 || cfg.Browser.Viewport.Height <= 0 {
		return nil, errors.New("browser.viewport dimensions must be positive")
	}
	if cfg.Search.MaxProfiles <= 0 {
		cfg.Search.MaxProfiles = 50 // fallback default
	}

	return &cfg, nil
}

// defaultConfig returns a sensible default configuration for local development.
func defaultConfig() Config {
	return Config{
		Logging: LoggingConfig{
			Level: "info",
		},
		Browser: BrowserConfig{
			Headless:  true,
			UserAgent: "Mozilla/5.0 (compatible; LinkedIn-POC/1.0; +https://example.local)",
			Viewport: struct {
				Width  int `json:"width"`
				Height int `json:"height"`
			}{
				Width:  1280,
				Height: 800,
			},
			TimeoutSeconds: 30,
		},
		Schedule: ScheduleConfig{
			BusinessHoursOnly: true,
			StartHour:         9,
			EndHour:           17,
		},
		Storage: StorageConfig{
			Type:     "json",
			Location: "state.json",
		},
		Search: SearchConfig{
			MaxProfiles: 25,
		},
		Stealth: StealthConfig{
			EnableHumanDelays: true,
			MinDelay:          100 * time.Millisecond,
			MaxDelay:          1200 * time.Millisecond,
		},
	}
}