# LinkedIn Automation System

An educational proof-of-concept LinkedIn automation system built in Go using the Rod browser automation library. This project demonstrates advanced browser automation techniques, human-like behavior simulation, and anti-detection mechanisms.

## ⚠️ Disclaimer

This project is for **EDUCATIONAL PURPOSES ONLY**. It is designed as a technical demonstration of browser automation and stealth techniques. Do not use this for actual LinkedIn automation as it may violate LinkedIn's Terms of Service.

## Features

- Advanced browser automation with Rod
- Human-like behavior simulation
- Anti-bot / anti-detection techniques
- Clean, modular Go architecture
- Persistent state and logging

## Modules

1. **Config Module** - Load config from YAML, override with environment variables
2. **Authentication Module** - Login handling, session management
3. **Stealth Module** - Human-like behavior simulation and anti-detection
4. **Search Module** - Search LinkedIn profiles by various criteria
5. **Connection Module** - Send connection requests with personalized notes
6. **Messaging Module** - Send follow-up messages to new connections
7. **State Management** - Persist requests, connections, and messages
8. **Logging & Error Handling** - Structured logging and error recovery

## Architecture

```
linkedin-automation/
├── cmd/
│   └── app/
│       └── main.go
├── config/
├── auth/
├── stealth/
├── search/
├── connect/
├── messaging/
├── storage/
├── logger/
├── utils/
└── internal/
    ├── browser/
    └── scheduler/
```

## Setup

1. Clone the repository
2. Install Go 1.21+
3. Run `go mod tidy`
4. Configure your environment variables
5. Run the application

## Configuration

Create a `.env` file with your LinkedIn credentials:

```env
LINKEDIN_EMAIL=your_email@example.com
LINKEDIN_PASSWORD=your_password
```

Create a `config.yaml` file:

```yaml
linkedin:
  session_file: "./sessions/linkedin_session.json"
  max_connections_per_day: 50
  
browser:
  headless: false
  user_agent: "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/91.0.4472.124 Safari/537.36"
  viewport_width: 1920
  viewport_height: 1080
  
stealth:
  enable_mouse_simulation: true
  enable_typing_simulation: true
  enable_random_delays: true
  
logging:
  level: "info"
  file: "./logs/linkedin_automation.log"
```

## Usage

```bash
go run cmd/app/main.go
```

## Stealth Techniques Implemented

1. Human-like mouse movement (Bezier curves, overshoot, micro-corrections)
2. Randomized timing patterns (think time, scroll delay, action delay)
3. Browser fingerprint masking (UA, viewport, navigator.webdriver)
4. Random scrolling behavior
5. Typing simulation with typos and corrections
6. Mouse hovering and idle movements
7. Activity scheduling (business hours + breaks)
8. Rate limiting and cooldowns

## Limitations

- This is a proof-of-concept, not a production tool
- LinkedIn actively works to prevent automation
- Captcha and 2FA are not bypassed
- Success rates will be low in practice

## License

This project is for educational purposes only.