package algos

import (
	"fmt"
	"time"

	core "ratelimiter"
)

type windowState struct {
	requestCount int
	windowStart  time.Time
}

type FixedWindow struct {
	maxRequests    int
	windowDuration time.Duration
	users          map[string]windowState
}

func NewFixedWindow(maxRequests int, windowDuration time.Duration) (*FixedWindow, error) {
	if maxRequests <= 0 {
		return nil, fmt.Errorf("max requests must be greater than zero")
	}
	if windowDuration <= 0 {
		return nil, fmt.Errorf("window duration must be greater than zero")
	}

	return &FixedWindow{
		maxRequests:    maxRequests,
		windowDuration: windowDuration,
		users:          make(map[string]windowState),
	}, nil
}

func (fw *FixedWindow) getOrCreateWindowState(userID string, now time.Time) windowState {
	state, exists := fw.users[userID]
	if !exists {
		state = windowState{windowStart: now}
	}

	if now.Sub(state.windowStart) >= fw.windowDuration {
		state = windowState{windowStart: now}
	}

	fw.users[userID] = state
	return state
}

func (fw *FixedWindow) Allow(userID string, now time.Time) core.Decision {
	state := fw.getOrCreateWindowState(userID, now)

	if state.requestCount >= fw.maxRequests {
		windowEnd := state.windowStart.Add(fw.windowDuration)
		return core.Decision{
			Allowed:    false,
			RetryAfter: windowEnd.Sub(now),
		}
	}

	state.requestCount++
	fw.users[userID] = state

	return core.Decision{Allowed: true}
}
