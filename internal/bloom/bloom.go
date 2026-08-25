// Package bloom 提供纯 Go 标准库实现的布隆过滤器。
package bloom

import (
	"encoding/hex"
	"hash/fnv"
	"math"
	"strconv"
	"sync"
)

// BloomFilter 线程安全的布隆过滤器。
type BloomFilter struct {
	mu        sync.RWMutex
	bits      []bool
	bitSize   int64
	hashCount int
	itemCount int64
}

// New 创建布隆过滤器。
func New(bitSize int64, hashCount int) *BloomFilter {
	if bitSize <= 0 {
		bitSize = 1
	}
	if hashCount <= 0 {
		hashCount = 1
	}
	return &BloomFilter{
		bits:      make([]bool, bitSize),
		bitSize:   bitSize,
		hashCount: hashCount,
	}
}

// Reset 清空过滤器。
func (bf *BloomFilter) Reset() {
	bf.mu.Lock()
	defer bf.mu.Unlock()
	for i := range bf.bits {
		bf.bits[i] = false
	}
	bf.itemCount = 0
}

// Add 添加元素，返回是否新增（若位已全置位则不算新增）。
func (bf *BloomFilter) Add(key string) bool {
	bf.mu.Lock()
	defer bf.mu.Unlock()
	positions := bf.positions(key)
	already := true
	for _, pos := range positions {
		if !bf.bits[pos] {
			bf.bits[pos] = true
			already = false
		}
	}
	if !already {
		bf.itemCount++
	}
	return !already
}

// Contains 判定元素可能存在（true）或一定不存在（false）。
func (bf *BloomFilter) Contains(key string) bool {
	bf.mu.RLock()
	defer bf.mu.RUnlock()
	positions := bf.positions(key)
	for _, pos := range positions {
		if !bf.bits[pos] {
			return false
		}
	}
	return true
}

// ItemCount 返回已添加元素数。
func (bf *BloomFilter) ItemCount() int64 {
	bf.mu.RLock()
	defer bf.mu.RUnlock()
	return bf.itemCount
}

// BitSize 返回位数组大小。
func (bf *BloomFilter) BitSize() int64 {
	bf.mu.RLock()
	defer bf.mu.RUnlock()
	return bf.bitSize
}

// HashCount 返回哈希次数。
func (bf *BloomFilter) HashCount() int {
	bf.mu.RLock()
	defer bf.mu.RUnlock()
	return bf.hashCount
}

// BitmapHex 返回位图的十六进制字符串表示。
func (bf *BloomFilter) BitmapHex() string {
	bf.mu.RLock()
	defer bf.mu.RUnlock()
	byteLen := (len(bf.bits) + 7) / 8
	buf := make([]byte, byteLen)
	for i, b := range bf.bits {
		if b {
			buf[i/8] |= 1 << (i % 8)
		}
	}
	return hex.EncodeToString(buf)
}

// LoadFromHex 从十六进制字符串恢复位图。
func (bf *BloomFilter) LoadFromHex(hexStr string) error {
	bf.mu.Lock()
	defer bf.mu.Unlock()
	data, err := hex.DecodeString(hexStr)
	if err != nil {
		return err
	}
	for i := range bf.bits {
		byteIdx := i / 8
		bitIdx := i % 8
		if byteIdx < len(data) {
			bf.bits[i] = (data[byteIdx] & (1 << bitIdx)) != 0
		} else {
			bf.bits[i] = false
		}
	}
	return nil
}

// positions 计算 key 对应的位数组下标（双哈希派生）。
func (bf *BloomFilter) positions(key string) []int64 {
	h1 := fnv32a(key)
	h2 := fnv32a(strconv.Itoa(int(h1)) + key)
	res := make([]int64, bf.hashCount)
	for i := 0; i < bf.hashCount; i++ {
		h := (int64(h1) + int64(i)*int64(h2)) % bf.bitSize
		if h < 0 {
			h += bf.bitSize
		}
		res[i] = h
	}
	return res
}

func fnv32a(s string) uint32 {
	h := fnv.New32a()
	_, _ = h.Write([]byte(s))
	return h.Sum32()
}

// EstimateFPR 估算当前误判率。
func (bf *BloomFilter) EstimateFPR() float64 {
	bf.mu.RLock()
	defer bf.mu.RUnlock()
	if bf.bitSize == 0 {
		return 0
	}
	n := float64(bf.itemCount)
	m := float64(bf.bitSize)
	k := float64(bf.hashCount)
	return math.Pow(1-math.Exp(-k*n/m), k)
}
