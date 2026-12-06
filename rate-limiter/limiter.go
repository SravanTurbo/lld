package ratelimiter

import "time"

type Limiter interface {
	allow(userId string, now time.Time) bool
}

type RateLimitResponse struct {
	allow bool
	remaining int
	retryAfter time.Time
}