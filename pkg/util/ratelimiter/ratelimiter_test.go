package ratelimiter_test

import (
	"context"
	"testing"
	"time"

	"github.com/ralucas/advent-of-code/pkg/util/ratelimiter"
)

func TestLimitConsumesInitialAndRefilledTokens(t *testing.T) {
	const refillRate = 100 * time.Millisecond
	limiter, cancel := newLimiter(t, 3, refillRate, 2)
	defer cancel()

	for i := 0; i < 3; i++ {
		if limiter.Limit(ratelimiter.Request{}) {
			t.Fatalf("request %d should be permitted from the initially full bucket", i+1)
		}
	}
	if !limiter.Limit(ratelimiter.Request{}) {
		t.Fatal("the empty bucket should limit requests")
	}

	waitForPermit(t, limiter)
	if limiter.Limit(ratelimiter.Request{}) {
		t.Fatal("the second token in the refill batch should permit a request")
	}
	if !limiter.Limit(ratelimiter.Request{}) {
		t.Fatal("the bucket should limit requests after both refilled tokens are consumed")
	}
}

func TestRefillContinuesUntilBucketReachesCapacity(t *testing.T) {
	const refillRate = 10 * time.Millisecond
	limiter, cancel := newLimiter(t, 2, refillRate, 1)
	defer cancel()

	for i := 0; i < 2; i++ {
		if limiter.Limit(ratelimiter.Request{}) {
			t.Fatalf("request %d should be permitted from the initially full bucket", i+1)
		}
	}
	if !limiter.Limit(ratelimiter.Request{}) {
		t.Fatal("the empty bucket should limit requests before it refills")
	}

	for refill := 1; refill <= 2; refill++ {
		waitForPermit(t, limiter)
		if !limiter.Limit(ratelimiter.Request{}) {
			t.Fatalf("bucket should be empty after consuming refill %d", refill)
		}
	}
}

func TestLimitConcurrentRequestsConsumesEachTokenOnce(t *testing.T) {
	const (
		tokenCount = 100
		requests   = 250
		refillRate = time.Hour
	)
	limiter, cancel := newLimiter(t, tokenCount, refillRate, tokenCount)
	defer cancel()

	start := make(chan struct{})
	results := make(chan bool, requests)
	for i := 0; i < requests; i++ {
		go func() {
			<-start
			results <- limiter.Limit(ratelimiter.Request{})
		}()
	}
	close(start)

	limited := 0
	for i := 0; i < requests; i++ {
		if <-results {
			limited++
		}
	}

	if got, want := requests-limited, tokenCount; got != want {
		t.Fatalf("permitted requests = %d, want %d (limited %d)", got, want, limited)
	}
}

func TestCloseRejectsRequestsAndIsIdempotent(t *testing.T) {
	const refillRate = time.Hour
	limiter, cancel := newLimiter(t, 1, refillRate, 1)
	defer cancel()

	if err := limiter.Close(); err != nil {
		t.Fatalf("Close() returned an error: %v", err)
	}
	if err := limiter.Close(); err != nil {
		t.Fatalf("second Close() returned an error: %v", err)
	}

	if !limiter.Limit(ratelimiter.Request{}) {
		t.Fatal("a closed limiter should reject requests")
	}
}

func newLimiter(t *testing.T, capacity int, refillRate time.Duration, refillAmt int) (*ratelimiter.TokenBucketRateLimiter, context.CancelFunc) {
	t.Helper()

	ctx, cancel := context.WithCancel(context.Background())
	limiter, err := ratelimiter.NewTokenBucketRateLimiter(ctx, capacity, refillRate, refillAmt)
	if err != nil {
		cancel()
		t.Fatalf("NewTokenBucketRateLimiter() returned an error: %v", err)
	}
	t.Cleanup(cancel)
	return limiter, cancel
}

func waitForPermit(t *testing.T, limiter *ratelimiter.TokenBucketRateLimiter) {
	t.Helper()

	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		if !limiter.Limit(ratelimiter.Request{}) {
			return
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatal("timed out waiting for a token")
}
