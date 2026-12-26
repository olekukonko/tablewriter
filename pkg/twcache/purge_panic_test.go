package twcache

import "testing"

func TestPurgePanicReleasesLock(t *testing.T) {
	cache := NewLRUEvict(2, func(string, int) { panic("eviction failed") })
	cache.Add("key", 1)
	func() {
		defer func() {
			if got := recover(); got != "eviction failed" {
				t.Fatalf("unexpected panic: %v", got)
			}
		}()
		cache.Purge()
	}()
	if !cache.mu.TryLock() {
		t.Fatal("Purge left the cache locked")
	}
	cache.mu.Unlock()
}
