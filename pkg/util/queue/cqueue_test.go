package queue_test

import (
	"fmt"
	"sync"
	"testing"

	"github.com/ralucas/advent-of-code/pkg/util/queue"
	"github.com/stretchr/testify/assert"
)

func TestCQueue(t *testing.T) {
	t.Skip("skipping cqueue test, needs fixed")
	var wg sync.WaitGroup
	q := queue.NewCQueue(5)
	var errors []error
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func(idx int) {
			err := q.Push(fmt.Sprintf("hello: %d", idx))
			// fmt.Printf("trying %d\n", idx)
			if err != nil {
				// fmt.Printf("push err [%d]: %v\n", idx, err)
				errors = append(errors, err)
			}
			wg.Done()
		}(i)
	}
	wg.Wait()
	fmt.Println(q.String())
	assert.Len(t, errors, 5)

	err := q.Push("should be full")
	assert.Error(t, err)
	assert.ErrorIs(t, err, queue.ErrQueueFull)

	for i := 0; i < 10; i++ {
		v, err := q.Pop()
		fmt.Println(v)
		if i < 5 {
			assert.NotEmpty(t, v)
			assert.NoError(t, err)
		} else {
			assert.Error(t, err)
			assert.ErrorIs(t, err, queue.ErrQueueEmpty)
		}
	}
}

func TestCQueue2(t *testing.T) {
	t.Skip("skipping cqueue test, needs fixed")
	q := queue.NewCQueue(5)

	for i := 0; i < 5; i++ {
		err := q.Push(fmt.Sprintf("hello: %d", i))
		assert.NoError(t, err)
	}

	for i := 0; i < 2; i++ {
		v, err := q.Pop()
		assert.NoError(t, err)
		assert.NotEmpty(t, v)
	}
	fmt.Println(q.String())
	for i := 0; i < 5; i++ {
		err := q.Push(fmt.Sprintf("again: %d", i))
		fmt.Println(q.String())
		if i < 2 {
			assert.NoError(t, err)
		} else {
			assert.Error(t, err)
		}
	}
	fmt.Println(q.String())
	for i := 0; i < 5; i++ {
		v, err := q.Pop()
		assert.NoError(t, err)
		assert.NotEmpty(t, v)
	}
}
