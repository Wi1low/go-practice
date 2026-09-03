// Package cache implements a generic memory cache
// which is suppported TTL(Time To Live) and LRU(Latest Recently Used)
//
// Target:
//   - sync.Map
//   - sync.RWMutex
//   - Generic
//   - time.Ticker to clean timely
//   - context to manage life cycle
//   - interface design
package cache

import (
	"time"
)

type Cache[K comparable, V any] interface {
	// Get returns value and the value exist or not(Only What hasn't expired truly exists.)
	// It will update the lru sequence
	Get(key K) (V, bool)

	// Set stores key value pairs
	// It will never expire if the ttl is 0
	Set(key K, value V, ttl time.Duration)

	// Delete the item of key
	Delete(key K)

	// Len returns the length of cache item.(excludes expire item)
	Len() int

	// Close the backend and clean the goroutine, also clear cache
	Close() error
}
