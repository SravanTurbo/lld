package ratelimiter

import (
	"sync"
	"time"
)

type TokenBucketConfig struct {
	Capacity int
	RefillRatePerSecond float32
}

func (c TokenBucketConfig) newLimiter() Limiter {
	return newTokenBucketLimiter(c)
}

type tokenBucket struct {
	mu sync.Mutex
	tokens float32
	lastRefillAt time.Time
}

type tokenBucketLimiter struct {
	mu sync.RWMutex
	capacity int
	refillRatePerSecond float32
	buckets map[string]*tokenBucket
}

func newTokenBucketLimiter(config TokenBucketConfig) *tokenBucketLimiter {
	return &tokenBucketLimiter{
		capacity: config.Capacity,
		refillRatePerSecond: config.RefillRatePerSecond,
		buckets: make(map[string]*tokenBucket),
	}
}

func (this *tokenBucketLimiter) allow(userId string, now time.Time) bool {
	// get bucket - create if not present
	this.mu.RLock()
	bucket, found := this.buckets[userId]
	this.mu.RUnlock()
	if !found {
		this.mu.Lock()
		//double-check
		if _, found := this.buckets[userId]; !found {
			this.buckets[userId] = &tokenBucket{tokens: float32(this.capacity), lastRefillAt: now}
		}
		bucket = this.buckets[userId]
		this.mu.Unlock()
	}

	bucket.mu.Lock()
	defer bucket.mu.Unlock()
	
	// add tokens based on refillTime, update refillTime & cap at capacity
	duration := now.Sub(bucket.lastRefillAt).Milliseconds()
	if duration > 0 {
		bucket.tokens += float32(duration) * (this.refillRatePerSecond) / 1000.0
		if bucket.tokens > float32(this.capacity) {
			bucket.tokens = float32(this.capacity)
		}

		bucket.lastRefillAt = now
	}

	// tokens < 0 block
	if bucket.tokens < 1 {
		return false
	}

	// deduct token
	bucket.tokens--

	return true
}