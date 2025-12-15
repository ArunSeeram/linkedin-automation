package main

import (
	"fmt"
	"os"

	"linkedin-automation/internal/browser"
	"linkedin-automation/internal/config"
	"linkedin-automation/internal/logger"
)

/*
A tiny placeholder CLI to verify packages build.

This will be replaced by the full main.go at the final step, per your request.
*/
func main() {
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to load config: %v\n", err)
		os.Exit(2)
	}

	log := logger.New(cfg.Logging)
	log.Info("placeholder CLI starting", "module", "cmd/placeholder")

	br, err := browser.New(cfg)
	if err != nil {
		log.Error("failed to init browser", "err", err)
		os.Exit(2)
	}
	defer br.Close()

	page := br.Rod.MustPage()
	log.Info("created placeholder page", "page", page.String())

	log.Info("placeholder run completed")
}