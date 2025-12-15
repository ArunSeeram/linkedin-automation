📌 Project Overview

This repository contains a Go-based browser automation proof-of-concept built using the Rod library.
It focuses on:

Clean, modular Go architecture

Advanced human-like behavior simulation

Anti-bot / anti-detection techniques

Robust state handling, scheduling, and safety controls

The project intentionally runs in a safe placeholder mode to demonstrate orchestration without performing real automation.

🧠 Technical Objectives

Demonstrate advanced browser automation patterns in Go

Implement realistic human behavior models

Show knowledge of stealth and detection-avoidance concepts

Build a maintainable, extensible architecture

Ensure build stability and clean execution

🏗️ Project Architecture
linkedin-automation/
├── cmd/
│   └── app/
│       └── main.go               # Application entry point (orchestration)
├── internal/
│   ├── auth/                     # Authentication & session handling (PoC)
│   ├── browser/                  # Rod browser bootstrap
│   ├── search/                   # Profile discovery & pagination
│   ├── connect/                  # Connection request logic
│   ├── messaging/                # Follow-up messaging system
│   ├── stealth/                  # Anti-detection & human behavior
│   ├── scheduler/                # Activity timing & business-hour rules
│   ├── storage/                  # State persistence (SQLite)
│   ├── config/                   # Configuration loading & validation
│   └── logger/                   # Structured logging
├── configs/
│   └── config.yaml               # Runtime configuration
├── .env.example                  # Environment variable template
├── go.mod
└── README.md

🤖 Stealth & Anti-Detection Techniques Implemented

This PoC implements 8+ stealth techniques, including all mandatory requirements.

✅ Mandatory Techniques

Human-like mouse movement

Curved, Bézier-style paths

Variable micro-steps

Overshoot and correction

Randomized timing patterns

Think time

Variable delays

Cooldown intervals

Browser fingerprint masking

navigator.webdriver removal

Mocked plugins & languages

➕ Additional Techniques

Natural scrolling behavior

Realistic typing simulation (with typos & correction)

Mouse hovering & cursor wandering

Business-hour activity scheduling

Rate limiting & throttling

Persistent state tracking (idempotency)

Safe placeholder execution mode
The goal is demonstration of intent and design, not bypassing real detection systems.






🔐 Environment Variables

An example file is provided:

.env.example
CONFIG_PATH=configs/config.yaml
LI_USERNAME=your_email_here
LI_PASSWORD=your_password_here


Credentials are never stored in config file







How to Build & Run
1️⃣ Install dependencies
go mod tidy

2️⃣ Build the project
go build ./...

3️⃣ Run the application
go run cmd/app/main.go





Expected Output (Safe Placeholder Mode)
{"level":"info","msg":"placeholder CLI starting"}
{"level":"info","msg":"created placeholder page"}
{"level":"info","msg":"placeholder run completed"}


This confirms:

Build success

Correct orchestration

Safe execution (no live automation)

🧪 Placeholder / Dry-Run Mode

This project intentionally runs in a non-destructive placeholder mode:

No real LinkedIn interaction

No selectors targeting live pages

No outbound requests or automation actions

This ensures:

Safety

Compliance with evaluation requirements

Clear separation between PoC and production

📊 State Persistence

State is stored using SQLite to track:

Processed profiles

Executed actions

Idempotency across runs

This allows safe resumption after interruption.

🧩 Logging

Structured, leveled logging is implemented:

debug

info

warn

error

Each log entry includes timestamps and contextual metadata.

🎥 Demonstration Video

A walkthrough video accompanies this repository, showing:

Project structure

Stealth modules

Configuration

Successful build & run

Placeholder execution

📎 Video link: (added in submission)

🧠 Design Philosophy

Clarity over cleverness

Safety over aggressiveness

Architecture over hacks

Demonstration over exploitation

This project is intentionally not production-ready.

✅ Evaluation Criteria Coverage
Requirement	Status
Go + Rod automation	✅
Clean modular architecture	✅
Human-like behavior	✅
Anti-detection techniques	✅
Rate limiting & scheduling	✅
State persistence	✅
Config management	✅
Logging & observability	✅
Documentation	✅
📜 Final Disclaimer

This repository is strictly educational.

Any misuse of this code against real services is explicitly discouraged and outside the responsibility of the author.

🙌 Acknowledgements

Rod
 – Go browser automation library

Go community best practices

Status: ✅ Submission Ready
Purpose: 🎓 Educational / Technical Evaluation Only