package twcache

import (
	"math"
	"testing"
)

func TestNaNKeysDoNotDisplaceEntries(t *testing.T) {
	for _, method := range []string{"Add", "GetOrCompute"} {
		t.Run(method, func(t *testing.T) {
			evictions := 0
			cache := NewLRUEvict(1, func(key float64, value int) { evictions++ })
			cache.Add(1, 10)
			for i := 0; i < 3; i++ {
				if method == "Add" {
					if cache.Add(math.NaN(), i) {
						t.Error("NaN evicted a usable entry")
					}
				} else if got := cache.GetOrCompute(math.NaN(), func() int { return i }); got != i {
					t.Fatalf("got %d, want %d", got, i)
				}
			}
			if n := cache.Len(); n != 1 {
				t.Errorf("Len = %d, capacity = 1", n)
			}
			if v, ok := cache.Get(1); !ok || v != 10 {
				t.Errorf("original entry = %d, %v", v, ok)
			}
			if evictions != 0 {
				t.Errorf("got %d unexpected evictions", evictions)
			}
			if method == "GetOrCompute" && cache.HitRate() != 0.25 {
				t.Errorf("hit rate = %v, want 0.25", cache.HitRate())
			}
		})
	}
}

func TestNaNInCompositeKey(t *testing.T) {
	type key struct{ X float64 }
	cache := NewLRU[key, int](1)
	cache.Add(key{math.NaN()}, 1)
	cache.GetOrCompute(key{math.NaN()}, func() int { return 2 })
	if n := cache.Len(); n != 0 {
		t.Fatalf("Len = %d, want 0", n)
	}
}
