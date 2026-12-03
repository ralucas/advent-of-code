package queue

import (
	"errors"
	"fmt"
	"sync"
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
	len  int
}

func NewCQueue(size int) *CQueue {
	q := make([]string, size)

	return &CQueue{
		q:    q,
		head: 0,
		tail: 0,
		len:  0,
		size: size,
		mu:   &sync.RWMutex{},
	}
}

func (q *CQueue) String() string {
	return fmt.Sprintf("%v\n", q.q)
}

func (q *CQueue) isEmpty() bool {
	return q.len == 0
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

	q.len -= 1

	return val, nil
}

func (q *CQueue) isFull() bool {
	return q.len == q.size
}

func (q *CQueue) Push(s string) error {
	q.mu.Lock()
	defer q.mu.Unlock()

	if q.isFull() {
		return ErrQueueFull
	}

	q.q[q.tail] = s

	if q.tail+1 != q.head {
		q.tail += 1
	}

	if q.tail == len(q.q) {
		q.tail = 0
	}

	q.len += 1

	return nil
}
