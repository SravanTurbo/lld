// req: concurrency, single process, fixed window
// algo: receive req -> check user's counters -> if req is allowed -> increment counter -> return, else -> return
// counters: {count, windowStart}
// config: Capacity, WindowSize
// ds: map[userId] *fwCounter
// API: Allow(userId)

package ratelimiter

import (
	"sync"
	"time"
)

type FixedWindowConfig struct {
	Capacity   int
	WindowSize time.Duration
}

func (c FixedWindowConfig) newLimiter() Limiter {
	return newfixedWindowLimiter(c)
}

type fwCounter struct {
	mu sync.Mutex
	count int
	windowStart time.Time
}

type fixedWindowLimiter struct {
	mu sync.RWMutex
	capacity int
	windowSize time.Duration
	counters map[string]*fwCounter
}

func newfixedWindowLimiter(config FixedWindowConfig) *fixedWindowLimiter {
	return &fixedWindowLimiter{
		windowSize: config.WindowSize,
		capacity: config.Capacity,
		counters: make(map[string]*fwCounter),
	}
}

func (this *fixedWindowLimiter) allow(userId string, now time.Time) bool {
	// get the counter or create if not present
	this.mu.RLock()
	counter, found := this.counters[userId]
	this.mu.RUnlock()

	if !found {
		this.mu.Lock()
		//double-check 
		if _, found = this.counters[userId]; !found {
			this.counters[userId] = &fwCounter{ count: 0, windowStart: now }
		}
		counter = this.counters[userId]
		this.mu.Unlock()
	} 
	
	counter.mu.Lock()
	defer counter.mu.Unlock()
	
	if found && now.Sub(counter.windowStart) > this.windowSize {
		// update counter if window expired
		counter.count = 0
		counter.windowStart = now
	}
	
	// check the count to block
	if counter.count >= this.capacity {
		return false
	}

	// increment count and update counters
	counter.count++

	return true
}



//follow-up:
// what changes if requirements evolve: configuration, algorithm? what are the abstractions?
// what changes if this becomes distributed?
// what should we measure? 
// - metrics (allow_total, deny_total, active_counters, lookup_latency, algorithm_latency, memory_usage), 
// - tracing (allow - lookup - algorithm - decision)
// - logging (only unusual events)
// Testing?





