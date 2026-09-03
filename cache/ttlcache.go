package cache

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"github.com/Wi1low/go-practice/collection"
)

var ErrCacheClosed = errors.New("cache has been closed")

type TTLCache[K comparable, V any] struct {
	// maxSize is the maxnium number of item
	// Which decides to pass the LRU item timeout
	maxSize int
	// cleanupInterval decides to clean periodically expiry item everytime
	cleanupInterval time.Duration

	// item 和linkItem 搭配
	item map[K]*entry[K, V]

	// 这里使用两个链表来控制并发等待时长，如果链表特别长，并且需要定时清理的话可能会阻塞特别长的时间
	// linkcache 双向链表维护 LRU 顺序
	// head 为最近访问的，tail为后面访问的
	cur *collection.DoublyLinkedList[*entry[K, V]]
	// back *collection.DoublyLinkedList[*entry[V]]
	// 用 sync.RWMutex 保护并发访问
	rwlock sync.RWMutex

	ctx context.Context

	cancelFunc context.CancelFunc
	closed     atomic.Bool
	onceClose  sync.Once

	stats *CacheStats
}

// entry is the inner structure of cache
type entry[K comparable, V any] struct {
	key        K
	value      V
	expireAt   time.Time // zero value = never expires
	lastAccess time.Time
}

func (e entry[K, V]) String() string {
	return fmt.Sprintf("key is %v,value is %v,expireAt is %v lastAccess is %v", e.key, e.value, e.expireAt, e.lastAccess)
}

func (e *entry[K, V]) IsExpire() bool {
	if e.expireAt.IsZero() {
		return false
	}
	return time.Since(e.expireAt) > 0
}
func (e *entry[K, V]) Equal(k *entry[K, V]) bool {
	return e.key == k.key
}

func NewTTLCache[K comparable, V any](maxSize int, cleanupInterval time.Duration) *TTLCache[K, V] {
	// NewTTLCache 内部用 context.Context 控制清理 goroutine 生命周期
	// Close() 调用 cancel() 取消 context，清理 goroutine 退出
	ctx, cancel := context.WithCancel(context.Background())

	ttlcache := &TTLCache[K, V]{
		maxSize:         maxSize,
		cleanupInterval: cleanupInterval,
		cur:             collection.NewDoublyLinkedList[*entry[K, V]](),
		item:            make(map[K]*entry[K, V], maxSize),
		// back:            collection.NewDoublyLinkedList[*entry[V]](),
		stats:      NewCacheStats(),
		ctx:        ctx,
		cancelFunc: cancel,
		closed:     atomic.Bool{},
	}

	go ttlcache.intervalCleanExpiry()

	return ttlcache
}

// 后台 goroutine 用 time.Ticker 定期扫描过期条目并删除
func (tc *TTLCache[K, V]) intervalCleanExpiry() {
	ticker := time.NewTicker(tc.cleanupInterval)

	for {
		select {
		case <-tc.ctx.Done():
			return
		case <-ticker.C:
			fmt.Println("===do cleaning work...===")
			tc.clean()
			fmt.Println("===finish cleaning work===")
		}
	}

}

// 后台 goroutine 用 time.Ticker 定期扫描过期条目并删除
func (tc *TTLCache[K, V]) clean() {
	// TODO clean item

	for k, v := range tc.item {
		if !v.IsExpire() {
			continue
		}
		tc.stats.IncrementEvictions()
		fmt.Printf("the key of %v is expire and now it will be cleaned\n", k)

		tc.rwlock.Lock()
		tc.Delete(k)
		tc.rwlock.Unlock()

		tc.stats.DecrementSize()
	}
}

// Get returns value and the value exist or not(Only What hasn't expired truly exists.)
// It will update the lru sequence
func (tc *TTLCache[K, V]) Get(key K) (V, bool) {
	var zero V

	tc.rwlock.RLock()
	item, ok := tc.item[key]
	tc.rwlock.RUnlock()
	if !ok {
		tc.stats.IncrementMisses()
		return zero, false
	}

	if item.IsExpire() {
		tc.stats.IncrementEvictions()

		tc.rwlock.Lock()
		tc.Delete(key)
		tc.rwlock.Unlock()

		return zero, false
	}

	item.lastAccess = time.Now()
	tc.cur.RemoveFirst(item, func(cur, v *entry[K, V]) bool {
		if cur.Equal(v) {
			return true
		}
		return false
	})
	tc.cur.PushFront(item)

	tc.stats.IncrementHits()

	return item.value, true
}
func (tc *TTLCache[K, V]) Set(key K, value V, ttl time.Duration) {
	tc.rwlock.Lock()
	defer tc.rwlock.Unlock()

	item, ok := tc.item[key]
	if ok {
		item.value = value
		item.lastAccess = time.Now()
		if ttl != 0 {
			item.expireAt = time.Now().Add(ttl)
		}
		item.expireAt = time.Time{}
		return
	}

	entry := &entry[K, V]{
		key:        key,
		value:      value,
		lastAccess: time.Now(),
		expireAt:   time.Time{},
	}

	// ttl is zero, which mean exists forever
	if ttl != 0 {
		entry.expireAt = time.Now().Add(ttl)
	}

	tc.item[key] = entry

	// ensure passing some expiry item
	if tc.Len() >= tc.maxSize {
		delete(tc.item, key)
		tc.cur.RemoveTail()
	}

	tc.cur.PushFront(entry)
}
func (tc *TTLCache[K, V]) Delete(key K) {
	item, ok := tc.item[key]
	if !ok {
		return
	}
	delete(tc.item, key)
	tc.cur.RemoveFirst(item, func(cur, v *entry[K, V]) bool {
		if cur.Equal(v) {
			return true
		}
		return false
	})
}
func (tc *TTLCache[K, V]) Len() int {
	return len(tc.item)
}
func (tc *TTLCache[K, V]) Close() error {
	if tc.closed.Load() {
		return ErrCacheClosed
	}

	tc.onceClose.Do(func() {
		tc.cancelFunc()
		tc.closed.Store(true)

	})
	return nil
}
func (tc *TTLCache[K, V]) Stats() *CacheStats {
	tc.stats.Size = int64(tc.Len())
	return tc.stats
}
