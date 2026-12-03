# Akatosh

A small countdown timer TUI written in Go with Bubble Tea.

I wanted to build this to get more familiar with Bubble Tea instead of following their tutorials and tweaking as I went.

## Install

```bash
go install github.com/Peejidle/akatosh@latest
```

## Usage

```bash
akatosh          # default 10 second timer
akatosh -t 90    # custom length in seconds
```

Press `q` to quit.

## What I learned

- Started as a plain Go loop with a ticker channel, then refactored into a Bubble Tea v2 TUI
- Organizing code into an `internal/` package
- `tea.Tick` fires once, so each tick schedules the next
- Validating input before it reaches the program logic

## Next Steps

- [ ] Pause/resume
- [ ] Lipgloss styling
- [ ] `flag.Duration` so users can type `1m30s`
- [ ] Notification when the timer finishes
- [ ] HH:MM:SS display for timers an hour or longer
