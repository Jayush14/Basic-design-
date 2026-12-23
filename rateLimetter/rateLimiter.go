package rateLimiter

import (
	"fmt"
	"time"

	"ratelimiter/models"
)

type Decision struct {
	Allowed    bool
	RetryAfter time.Duration
}

type RateLimiter interface {
	Allow(userID string, now time.Time) Decision
}

type TieredRateLimiter struct {
	limiters map[models.UserTier]RateLimiter
}

func NewTieredRateLimiter(limiters map[models.UserTier]RateLimiter) (*TieredRateLimiter, error) {
	if len(limiters) == 0 {
		return nil, fmt.Errorf("at least one tier limiter must be configured")
	}

	configuredLimiters := make(map[models.UserTier]RateLimiter, len(limiters))
	for tier, limiter := range limiters {
		if limiter == nil {
			return nil, fmt.Errorf("limiter for tier %q must not be nil", tier)
		}
		configuredLimiters[tier] = limiter
	}

	return &TieredRateLimiter{limiters: configuredLimiters}, nil
}

func (t *TieredRateLimiter) Allow(userID string, tier models.UserTier, now time.Time) (Decision, error) {
	limiter, exists := t.limiters[tier]
	if !exists {
		return Decision{}, fmt.Errorf("no rate limiter configured for tier %q", tier)
	}

	return limiter.Allow(userID, now), nil
}
