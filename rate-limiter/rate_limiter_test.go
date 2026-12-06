package ratelimiter

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var t0 = time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

func allowN(l Limiter, key string, now time.Time, n int) int {
	count := 0 
	for i := 0; i < n; i++ {
		if l.allow(key, now) {
			count++
		}
	}

	return count
}

func TestFixedWindow_AllowsUpToCapacity(t *testing.T) {
	l := FixedWindowConfig{Capacity: 3, WindowSize: time.Minute}.newLimiter()
	got := allowN(l, "u1", t0, 4)
	assert.Equal(t, 3, got)
}

func TestFixedWindow_ResetsAtWindowBoundary(t *testing.T) {
	l := FixedWindowConfig{Capacity: 1, WindowSize: time.Minute}.newLimiter()
	
	allowed := l.allow("u1", t0)
	require.Equal(t, true, allowed)

	allowed = l.allow("u1", t0.Add(59 * time.Second))
	require.Equal(t, false, allowed)

	allowed = l.allow("u1", t0.Add(61 * time.Second))
	assert.Equal(t, true, allowed)
}

func TestFixedWindow_KeysIsolated(t *testing.T) {
	l := FixedWindowConfig{Capacity: 1, WindowSize: time.Minute}.newLimiter()
	
	allowed := l.allow("u1", t0)
	require.Equal(t, true, allowed)

	allowed = l.allow("u2", t0)
	assert.Equal(t, true, allowed)
}

func TestTokenBucket_StartsFull(t *testing.T) {
	l := TokenBucketConfig{Capacity: 3, RefillRatePerSecond: 1}.newLimiter()
	got := allowN(l, "u1", t0, 4)
	assert.Equal(t, 3, got)
}

func TestTokenBucket_FractionalRefillsAccumulate(t *testing.T) {
	l := TokenBucketConfig{Capacity: 1, RefillRatePerSecond: 2}.newLimiter()
	allowed := l.allow("u1", t0)
	require.Equal(t, true, allowed)

	allowed = l.allow("u1", t0.Add(250*time.Millisecond)) //+0.5 tokens
	require.Equal(t, false, allowed)

	allowed = l.allow("u1", t0.Add(500 * time.Millisecond)) //+0.5 more = 1
	assert.Equal(t, true, allowed)
}

func TestTokenBucket_CapsAtCapacity(t *testing.T) {
	l := TokenBucketConfig{Capacity: 2, RefillRatePerSecond: 10}.newLimiter()
	got := allowN(l, "u1", t0.Add(time.Hour), 3)
	assert.Equal(t, 2, got)
}

func TestRateLimiter_DefaultIsPerEndpoint(t *testing.T) {
	rl := NewRateLimiter(
		[]EndpointConfig{},
		EndpointConfig{Algo: FixedWindowConfig{Capacity: 1, WindowSize: time.Minute}},
	)
	rl.now = func() time.Time { return t0 }

	allowed := rl.Allow("/a", "u1")
	require.Equal(t, true, allowed)

	allowed = rl.Allow("/b", "u1")
	assert.Equal(t, true, allowed)
}

func TestFixedWindow_ConcurrentAllowsExactlyCapacity(t *testing.T) {
	l := FixedWindowConfig{Capacity: 50, WindowSize: time.Minute}.newLimiter()
	var allowed atomic.Int32
	var wg sync.WaitGroup
	start := make(chan struct{})    //barrier
	for i := 0; i < 200; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start                 // block until released
			if l.allow("u1", t0) {
				allowed.Add(1)
			}
		}()
	}
	close(start)                   // release all 200 at once
	wg.Wait()
	if got := allowed.Load(); got != 50 {
		t.Fatalf("allowed %d, want 50", got)
	}
}