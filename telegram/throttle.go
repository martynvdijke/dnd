package telegram

import (
	"sync"
	"time"
)

const (
	commandRateWindow  = 60 * time.Second
	commandRateMax     = 20
	commandRateMessage = "⏳ Slow down — too many commands, try again in a moment."
)

// slidingLimiter is a small per-key sliding-window rate limiter with an
// injectable clock and reset hook for tests.
type slidingLimiter struct {
	mu     sync.Mutex
	window time.Duration
	max    int
	now    func() time.Time
	hits   map[int64][]time.Time
}

func newSlidingLimiter(window time.Duration, max int) *slidingLimiter {
	return &slidingLimiter{
		window: window,
		max:    max,
		now:    time.Now,
		hits:   map[int64][]time.Time{},
	}
}

// allow records an event for key when it fits inside the window. It returns
// false when the key has already used its allowance.
func (l *slidingLimiter) allow(key int64) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()
	cutoff := now.Add(-l.window)
	prior := l.hits[key]
	kept := prior[:0]
	for _, t := range prior {
		if t.After(cutoff) {
			kept = append(kept, t)
		}
	}
	if len(kept) >= l.max {
		l.hits[key] = kept
		return false
	}
	l.hits[key] = append(kept, now)
	return true
}

// reset clears all recorded events.
func (l *slidingLimiter) reset() {
	l.mu.Lock()
	l.hits = map[int64][]time.Time{}
	l.mu.Unlock()
}

var commandLimiter = newSlidingLimiter(commandRateWindow, commandRateMax)

// allowCommand reports whether a normal Telegram command may run for the user.
func allowCommand(tgUserID int64) bool {
	return commandLimiter.allow(tgUserID)
}

// commandThrottleExempt reports whether a command bypasses the general command
// limit so linking, recovery and cancellations always work.
func commandThrottleExempt(name string) bool {
	if cmd, ok := findCommand(name); ok {
		name = cmd.name
	}
	switch name {
	case "login", "start", "unlink", "cancel":
		return true
	}
	return false
}
