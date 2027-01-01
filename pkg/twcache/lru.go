package twcache

import (
	"sync"
	"sync/atomic"
)

// EvictCallback is a function called when an entry is evicted.
// This includes evictions during Purge or Resize operations.
type EvictCallback[K comparable, V any] func(key K, value V)

// entry represents a single item in the LRU linked list.
// It holds the key, value, and pointers to prev/next entries.
type entry[K comparable, V any] struct {
	key   K
	value V
	prev  *entry[K, V]
	next  *entry[K, V]
}

// LRU is a thread-safe, generic LRU cache with a fixed size.
// It has zero dependencies, high performance, and full features.
type LRU[K comparable, V any] struct {
	size    int
	items   map[K]*entry[K, V]
	head    *entry[K, V] // Most Recently Used
	tail    *entry[K, V] // Least Recently Used
	onEvict EvictCallback[K, V]

	mu     sync.Mutex
	hits   atomic.Int64
	misses atomic.Int64
}

// NewLRU creates a new LRU cache with the given size.
// Returns nil if size <= 0, acting as a disabled cache.
// Caps size at 100,000 for reasonableness.
func NewLRU[K comparable, V any](size int) *LRU[K, V] {
	return NewLRUEvict[K, V](size, nil)
}

// NewLRUEvict creates a new LRU cache with an eviction callback.
// The callback is optional and called on evictions.
// Returns nil if size <= 0.
func NewLRUEvict[K comparable, V any](size int, onEvict EvictCallback[K, V]) *LRU[K, V] {
	if size <= 0 {
		return nil // nil = disabled cache (fast path in hot code)
	}
	if size > 100_000 {
		size = 100_000 // reasonable upper bound
	}
	return &LRU[K, V]{
		size:    size,
		items:   make(map[K]*entry[K, V], size),
		onEvict: onEvict,
	}
}

// A key containing NaN cannot be looked up or deleted from the map on eviction.
func cacheableKey[K comparable](key K) bool {
	return key == key //nolint:gocritic // Intentional self-comparison also handles composite keys.
}

// Add inserts or updates a key-value pair.
// Evicts the oldest if cache is full.
// Keys unequal to themselves (such as NaN) are not stored.
// Returns true if an eviction occurred.
func (c *LRU[K, V]) Add(key K, value V) (evicted bool) {
	if c == nil || c.size <= 0 {
		return false
	}
	var old *entry[K, V]
	func() {
		c.mu.Lock()
		// Deferred so a panic (e.g. an unhashable dynamic key when
		// K is any) cannot leave the cache permanently locked.
		defer c.mu.Unlock()
		if e, ok := c.items[key]; ok {
			e.value = value
			c.moveToFront(e)
			return
		}
		if !cacheableKey(key) {
			return
		}
		if len(c.items) >= c.size {
			old = c.removeOldest()
		}
		e := &entry[K, V]{key: key, value: value}
		c.addToFront(e)
		c.items[key] = e
	}()
	evicted = old != nil
	c.notifyEvict(old)
	return evicted
}

// Cap returns the maximum capacity of the cache.
func (c *LRU[K, V]) Cap() int {
	if c == nil {
		return 0
	}
	return c.size
}

// Get retrieves a value by key if it exists.
// Returns the value and true if found, else zero and false.
// Updates the entry to most recently used.
func (c *LRU[K, V]) Get(key K) (V, bool) {
	if c == nil || c.size <= 0 {
		var zero V
		return zero, false
	}
	c.mu.Lock()
	defer c.mu.Unlock()

	e, ok := c.items[key]
	if !ok {
		c.misses.Add(1)
		var zero V
		return zero, false
	}
	c.hits.Add(1)
	c.moveToFront(e)
	return e.value, true
}

// GetOrCompute retrieves a value or computes it if missing.
// Ensures no double computation under concurrency for cacheable keys.
// Keys unequal to themselves always compute a value without storing it.
// Ideal for expensive computations like twwidth.
func (c *LRU[K, V]) GetOrCompute(key K, compute func() V) V {
	if c == nil || c.size <= 0 {
		return compute()
	}

	var old *entry[K, V]
	value := func() V {
		c.mu.Lock()
		// Deferred so a panic anywhere below (unhashable dynamic
		// key, or compute itself) releases the lock.
		defer c.mu.Unlock()
		if e, ok := c.items[key]; ok {
			c.moveToFront(e)
			c.hits.Add(1)
			return e.value
		}
		c.misses.Add(1)
		// Keep the lock held while computing so concurrent callers
		// do not duplicate the work.
		v := compute()
		if !cacheableKey(key) {
			return v
		}
		// Double-check: someone might have added it while computing
		if e, ok := c.items[key]; ok {
			e.value = v
			c.moveToFront(e)
			return v
		}
		if len(c.items) >= c.size {
			old = c.removeOldest()
		}
		e := &entry[K, V]{key: key, value: v}
		c.addToFront(e)
		c.items[key] = e
		return v
	}()
	c.notifyEvict(old)
	return value
}

// HitRate returns the cache hit ratio (0.0 to 1.0).
// Based on hits / (hits + misses).
func (c *LRU[K, V]) HitRate() float64 {
	if c == nil {
		return 0
	}
	h := c.hits.Load()
	m := c.misses.Load()
	total := h + m
	if total == 0 {
		return 0.0
	}
	return float64(h) / float64(total)
}

// Len returns the current number of items in the cache.
func (c *LRU[K, V]) Len() int {
	if c == nil || c.size <= 0 {
		return 0
	}
	c.mu.Lock()
	n := len(c.items)
	c.mu.Unlock()
	return n
}

// Purge clears all entries from the cache.
// Calls onEvict for each entry if set.
// Resets hit/miss counters.
func (c *LRU[K, V]) Purge() {
	if c == nil || c.size <= 0 {
		return
	}
	var evicted []*entry[K, V]
	func() {
		c.mu.Lock()
		defer c.mu.Unlock()
		if c.onEvict != nil {
			evicted = make([]*entry[K, V], 0, len(c.items))
			for _, e := range c.items {
				evicted = append(evicted, e)
			}
		}
		c.items = make(map[K]*entry[K, V], c.size)
		c.head = nil
		c.tail = nil
		c.hits.Store(0)
		c.misses.Store(0)
	}()
	for _, e := range evicted {
		c.notifyEvict(e)
	}
}

// Remove deletes a key from the cache.
// Returns true if the key was found and removed.
func (c *LRU[K, V]) Remove(key K) bool {
	if c == nil || c.size <= 0 {
		return false
	}
	c.mu.Lock()
	defer c.mu.Unlock()

	e, ok := c.items[key]
	if !ok {
		return false
	}
	c.removeNode(e)
	delete(c.items, key)
	return true
}

// RemoveOldest removes and returns the least recently used item.
// Returns key, value, and true if an item was removed.
// Calls onEvict if set.
func (c *LRU[K, V]) RemoveOldest() (key K, value V, ok bool) {
	if c == nil || c.size <= 0 {
		return
	}
	var old *entry[K, V]
	func() {
		c.mu.Lock()
		defer c.mu.Unlock()
		old = c.removeOldest()
	}()
	if old == nil {
		return
	}
	c.notifyEvict(old)
	return old.key, old.value, true
}

// addToFront adds an entry to the front of the list.
func (c *LRU[K, V]) addToFront(e *entry[K, V]) {
	e.prev = nil
	e.next = c.head
	if c.head != nil {
		c.head.prev = e
	}
	c.head = e
	if c.tail == nil {
		c.tail = e
	}

}

// moveToFront moves an entry to the front (MRU position).
func (c *LRU[K, V]) moveToFront(e *entry[K, V]) {
	if c.head == e {
		return
	}
	c.removeNode(e)
	c.addToFront(e)
}

// removeNode removes an entry from the linked list.
func (c *LRU[K, V]) removeNode(e *entry[K, V]) {
	if e.prev != nil {
		e.prev.next = e.next
	} else {
		c.head = e.next
	}
	if e.next != nil {
		e.next.prev = e.prev
	} else {
		c.tail = e.prev
	}
	e.prev = nil
	e.next = nil
}

// removeOldest removes the tail entry (LRU) and deletes it from the map.
// The caller must hold the lock and pass the returned entry to notifyEvict
// after releasing it, so the callback may use the cache itself.
func (c *LRU[K, V]) removeOldest() *entry[K, V] {
	if c.tail == nil {
		return nil
	}
	e := c.tail
	c.removeNode(e)
	delete(c.items, e.key)
	return e
}

// notifyEvict calls onEvict for an evicted entry. It must be called
// without the cache lock held.
func (c *LRU[K, V]) notifyEvict(e *entry[K, V]) {
	if e != nil && c.onEvict != nil {
		c.onEvict(e.key, e.value)
	}
}
