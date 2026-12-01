package queue

import (
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
)

var (
	ErrQueueEmpty = errors.New("queue empty")
	ErrQueueFull  = errors.New("queue full")
)

type CQueue struct {
	mu   *sync.RWMutex
	q    []string
	head int
	tail int
	size int
	full *atomic.Bool
}

func NewCQueue(size int) *CQueue {
	q := make([]string, size)

	return &CQueue{
		q:    q,
		head: 0,
		tail: 0,
		mu:   &sync.RWMutex{},
		full: &atomic.Bool{},
	}
}

func (q *CQueue) String() string {
	return fmt.Sprintf("%v\n", q.q)
}

func (q *CQueue) isEmpty() bool {
	return q.tail == q.head
}

func (q *CQueue) Pop() (string, error) {
	q.mu.Lock()
	defer q.mu.Unlock()

	if q.isEmpty() {
		return "", ErrQueueEmpty
	}

	if q.head == len(q.q) {
		q.head = 0
	}

	val := q.q[q.head]
	q.q[q.head] = ""
	q.head += 1

	q.setFull()

	return val, nil
}

func (q *CQueue) setFull() bool {
	if q.head > q.tail && (q.head-q.tail == 1) {
		fmt.Printf("full 1")
		return q.full.Swap(true)
	}

	if q.head < q.tail && (q.tail-q.head == len(q.q)) {
		fmt.Printf("full 2")
		return q.full.Swap(true)
	}

	if q.tail == len(q.q) && q.head == 0 {
		fmt.Printf("full 3")
		return q.full.Swap(true)
	}

	return q.full.CompareAndSwap(q.full.Load(), false)
}

func (q *CQueue) Push(s string) error {
	q.mu.Lock()
	defer q.mu.Unlock()

	if q.full.Load() {
		return ErrQueueFull
	}

	if q.tail == len(q.q) && q.head > 0 {
		q.tail = 0
	}

	q.q[q.tail] = s

	q.setFull()

	if q.tail+1 != q.head {
		q.tail += 1
	}

	return nil
}
