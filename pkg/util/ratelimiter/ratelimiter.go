package ratelimiter

import (
	"context"
	"log"
	"sync"
	"sync/atomic"
	"time"
)

const (
	defaultCapacity   = 10
	defaultRefillAmt  = 10
	defaultRefillRate = 1000 * time.Millisecond
)

type Request struct {
	req any
}

type RateLimiter interface {
	Limit(req Request) bool
	Close() error
}

type TokenBucketRateLimiter struct {
	capacity   int
	bucket     chan struct{}
	refillRate time.Duration
	refillAmt  int
	close      chan struct{}
	closed     atomic.Bool
	closeOnce  *sync.Once
}

func NewTokenBucketRateLimiter(ctx context.Context, capacity int, refillRate time.Duration, refillAmt int) (*TokenBucketRateLimiter, error) {
	if capacity <= 0 {
		log.Printf("setting capacity to default")
		capacity = defaultCapacity
	}
	if refillAmt <= 0 {
		refillAmt = defaultRefillAmt
	}
	if refillRate <= time.Duration(0) {
		refillRate = defaultRefillRate
	}
	t := &TokenBucketRateLimiter{
		capacity:   capacity,
		refillRate: refillRate,
		bucket:     make(chan struct{}, capacity),
		refillAmt:  refillAmt,
		close:      make(chan struct{}),
		closeOnce:  &sync.Once{},
	}

	for range capacity {
		t.bucket <- struct{}{}
	}

	log.Printf("starting: %d", len(t.bucket))

	go func() {
		t.start(ctx)
	}()

	return t, nil
}

func (t *TokenBucketRateLimiter) start(ctx context.Context) error {
	ticker := time.NewTicker(t.refillRate)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			log.Print("done called")
			t.Close()
			return nil
		case <-ticker.C:
			for range t.refillAmt {
				select {
				case t.bucket <- struct{}{}:
				default:
				}
			}
			// log.Printf("refilled: %d", len(t.bucket))
		case <-t.close:
			log.Print("closed")
			return nil
		}
	}
}

func (t *TokenBucketRateLimiter) Limit(req Request) bool {
	if t.closed.Load() {
		return true
	}

	// log.Printf("called: %d", len(t.bucket))
	select {
	case <-t.bucket:
		// log.Printf("consumed: %d", len(t.bucket))
		return false
	default:
		return true
	}
}

func (t *TokenBucketRateLimiter) Close() error {
	t.closeOnce.Do(func() {
		close(t.close)
		t.closed.Store(true)
	})
	return nil
}
