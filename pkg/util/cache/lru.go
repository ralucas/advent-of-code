package cache

import "errors"

var (
	ErrNotFound    = errors.New("key not found")
)

type node struct {
	key  string
	val  any
	prev *node
	next *node
}

type LRUCache struct {
	cache map[string]*node
	size  int
	head  *node
	tail  *node
}

func NewLRUCache(size int) *LRUCache {
	return &LRUCache{
		cache: make(map[string]*node),
		size:  size,
	}
}

func (l *LRUCache) Get(key string) (any, error) {
	val, ok := l.cache[key]
	if !ok {
		return nil, ErrNotFound
	}

	err := l.update(val)
	if err != nil {
		return nil, err
	}

	return val.val, nil
}

func (l *LRUCache) Put(key string, val interface{}) error {
	curval, ok := l.cache[key]
	if ok {
		curval.val = val
		return l.update(curval)
	}

	return l.add(key, val)
}

func (l *LRUCache) update(val *node) error {
	if val == l.head {
		return nil
	}

	if val.prev != nil {
		val.prev.next = val.next
	}
	if val.next != nil {
		val.next.prev = val.prev
	} else {
		l.tail = val.prev
	}

	val.prev = nil
	val.next = l.head
	if l.head != nil {
		l.head.prev = val
	}
	l.head = val
	if l.tail == nil {
		l.tail = val
	}

	return nil
}

func (l *LRUCache) add(key string, val any) error {
	if l.size <= 0 {
		return nil
	}

	if l.isFull() {
		err := l.evict()
		if err != nil {
			return err
		}
	}

	entry := &node{key: key, val: val, next: l.head}
	if l.head != nil {
		l.head.prev = entry
	} else {
		l.tail = entry
	}
	l.head = entry
	l.cache[key] = entry

	return nil
}

// isFull checks if the cache is filled
func (l *LRUCache) isFull() bool {
	return len(l.cache) >= l.size
}

// evict removes the key from cache
// sets the tail to a new tail
func (l *LRUCache) evict() error {
	if l.tail == nil {
		return nil
	}

	evictKey := l.tail.key
	prev := l.tail.prev
	l.tail = prev
	if l.tail == nil {
		l.head = nil
	} else {
		l.tail.next = nil
	}
	// remove key from internal map cache
	delete(l.cache, evictKey)

	return nil
}
