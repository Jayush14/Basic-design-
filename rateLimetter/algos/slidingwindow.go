package algos

import (
	"fmt"
	"time"

	core "ratelimiter"
)

type SlidingWindowLog struct {
	maxRequests    int
	windowDuration time.Duration
	users          map[string][]time.Time
}

func NewSlidingWindowLog(maxRequests int, windowDuration time.Duration) (*SlidingWindowLog, error) {
	if maxRequests <= 0 {
		return nil, fmt.Errorf("max requests must be greater than zero")
	}
	if windowDuration <= 0 {
		return nil, fmt.Errorf("window duration must be greater than zero")
	}

	return &SlidingWindowLog{
		maxRequests:    maxRequests,
		windowDuration: windowDuration,
		users:          make(map[string][]time.Time),
	}, nil
}

func (sw *SlidingWindowLog) Allow(userID string, now time.Time) core.Decision {
	cutoff := now.Add(-sw.windowDuration)
	requests := sw.users[userID]
	activeRequests := requests[:0]

	for _, requestTime := range requests {
		if requestTime.After(cutoff) {
			activeRequests = append(activeRequests, requestTime)
		}
	}

	if len(activeRequests) >= sw.maxRequests {
		sw.users[userID] = activeRequests
		windowEnd := activeRequests[0].Add(sw.windowDuration)
		return core.Decision{
			Allowed:    false,
			RetryAfter: windowEnd.Sub(now),
		}
	}

	activeRequests = append(activeRequests, now)
	sw.users[userID] = activeRequests
	return core.Decision{Allowed: true}
}
