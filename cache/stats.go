package cache

import (
	"strconv"
	"strings"
	"sync/atomic"
)

type CacheStats struct {
	// Get 命中次数
	Hits int64

	// Get 未命中次数（含过期）
	Misses int64

	// 因 LRU 淘汰的次数
	Evictions int64

	// 整个cache的长度
	Size int64
}

func NewCacheStats() *CacheStats {
	return &CacheStats{
		Hits:      0,
		Misses:    0,
		Evictions: 0,
		Size:      0,
	}
}
func (cs CacheStats) String() string {
	sb := strings.Builder{}
	sb.WriteString("Cache Stats:\n")
	// new line
	sb.WriteString("Hits: ")
	sb.WriteString(strconv.Itoa(int(cs.Hits)))
	sb.WriteString("\n")
	// new line
	sb.WriteString("Misses: ")
	sb.WriteString(strconv.Itoa(int(cs.Misses)))
	sb.WriteString("\n")
	// new line
	sb.WriteString("Evictions: ")
	sb.WriteString(strconv.Itoa(int(cs.Evictions)))
	sb.WriteString("\n")
	// new line
	sb.WriteString("Size: ")
	sb.WriteString(strconv.Itoa(int(cs.Size)))
	sb.WriteString("\n")
	return sb.String()
}

func (cs *CacheStats) IncrementHits() {
	atomic.AddInt64(&cs.Hits, 1)
}
func (cs *CacheStats) DecrementHits() {
	atomic.AddInt64(&cs.Hits, -1)
}
func (cs *CacheStats) IncrementMisses() {
	atomic.AddInt64(&cs.Misses, 1)
}
func (cs *CacheStats) DecrementMisses() {
	atomic.AddInt64(&cs.Misses, -1)
}
func (cs *CacheStats) IncrementEvictions() {
	atomic.AddInt64(&cs.Evictions, 1)
}
func (cs *CacheStats) DecrementEvictions() {
	atomic.AddInt64(&cs.Evictions, -1)
}
func (cs *CacheStats) IncrementSize() {
	atomic.AddInt64(&cs.Size, 1)
}
func (cs *CacheStats) DecrementSize() {
	atomic.AddInt64(&cs.Size, -1)
}
