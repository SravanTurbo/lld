package ratelimiter

import "time"

type RateLimiter struct {
	limiters map[string]Limiter
	defaultLimiter Limiter

	now func() time.Time
}

func NewRateLimiter(configs []EndpointConfig, defaultConfig EndpointConfig) RateLimiter {
	var ratelimiter RateLimiter

	for _, cfg := range configs {
		ratelimiter.limiters[cfg.Endpoint] = cfg.Algo.newLimiter()
	}

	ratelimiter.defaultLimiter = defaultConfig.Algo.newLimiter()

	ratelimiter.now = time.Now

	return ratelimiter
}

func (this *RateLimiter) Allow(endpoint string, userId string) bool {
	limiter, found := this.limiters[endpoint]
	if !found {
		limiter = this.defaultLimiter
	}

	return limiter.allow(userId, this.now())
}
