package cache

import (
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestTTLCache(t *testing.T) {
	ttlcache := NewTTLCache[string, string](5, 2*time.Second)
	ttlcache.Set("a", "A", 5*time.Second)
	ttlcache.Set("b", "B", 500*time.Millisecond)
	ttlcache.Set("c", "C", 0)
	ttlcache.Set("d", "D", 900*time.Millisecond)

	// ttlcache.Set("d", "D", 0)
	// ttlcache.Set("e", "E", 1*time.Minute)
	// printItem(t, ttlcache.item)

	d, ok := ttlcache.Get("d")
	assert.Equal(t, d, "D")
	assert.True(t, ok)

	fmt.Println(ttlcache.Stats())

	time.Sleep(3 * time.Second)
	fmt.Println(ttlcache.Stats())

	c, ok := ttlcache.Get("c")
	assert.Equal(t, c, "C")
	assert.True(t, ok)
}

func TestTTLCacheClose(t *testing.T) {
	ttlcache := NewTTLCache[string, string](5, 2*time.Second)
	ttlcache.Set("a", "A", 5*time.Second)
	ttlcache.Set("b", "B", 500*time.Millisecond)
	ttlcache.Set("c", "C", 900*time.Millisecond)
	// ttlcache.Set("d", "D", 0)
	// ttlcache.Set("e", "E", 1*time.Minute)
	// printItem(t, ttlcache.item)

	c, ok := ttlcache.Get("c")
	assert.Equal(t, c, "C")
	assert.True(t, ok)

	fmt.Println(ttlcache.Stats())
	go func() {
		time.Sleep(100 * time.Millisecond)
		assert.Nil(t, ttlcache.Close())
	}()
	time.Sleep(3 * time.Second)
	fmt.Println(ttlcache.Stats())
	assert.NotNil(t, ttlcache.Close())

	c, ok = ttlcache.Get("c")
	assert.Equal(t, c, "")
	assert.False(t, ok)

}

func printItem[K comparable, V any](t *testing.T, items map[K]V) {
	for k, v := range items {
		fmt.Printf("key is %v,value is %v\n", k, v)
	}
}
