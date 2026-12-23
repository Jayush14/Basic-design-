package algos

import (
	"fmt"
	"time"

	core "ratelimiter"
)

type bucketState struct {
	tokens     int
	lastUpdate time.Time
}

type TokenBucket struct {
	capacity       int
	refillInterval time.Duration
	users          map[string]bucketState
}

func NewTokenBucket(capacity int, refillInterval time.Duration) (*TokenBucket, error) {
	if capacity <= 0 {
		return nil, fmt.Errorf("capacity must be greater than zero")
	}
	if refillInterval <= 0 {
		return nil, fmt.Errorf("refill interval must be greater than zero")
	}

	return &TokenBucket{
		capacity:       capacity,
		refillInterval: refillInterval,
		users:          make(map[string]bucketState),
	}, nil
}

func (tb *TokenBucket) Allow(userID string, now time.Time) core.Decision {
	state, exists := tb.users[userID]
	if !exists {
		// New users start with a full bucket.
		state = bucketState{tokens: tb.capacity, lastUpdate: now}
	} else {
		elapsed := now.Sub(state.lastUpdate)
		if elapsed > 0 {
			earnedTokens := int(elapsed / tb.refillInterval)
			if earnedTokens > 0 {
				remainingCapacity := tb.capacity - state.tokens
				if earnedTokens >= remainingCapacity {
					state.tokens = tb.capacity
					// Discard extra refill time once full; it must not bank tokens.
					state.lastUpdate = now
				} else {
					state.tokens += earnedTokens
					// Advance only by complete intervals, preserving partial elapsed time.
					state.lastUpdate = state.lastUpdate.Add(time.Duration(earnedTokens) * tb.refillInterval)
				}
			}
		}
	}

	if state.tokens == 0 {
		elapsedSinceRefill := now.Sub(state.lastUpdate)
		retryAfter := tb.refillInterval
		if elapsedSinceRefill > 0 {
			retryAfter -= elapsedSinceRefill % tb.refillInterval
		}
		tb.users[userID] = state
		return core.Decision{Allowed: false, RetryAfter: retryAfter}
	}

	state.tokens--
	tb.users[userID] = state
	return core.Decision{Allowed: true}
}
