package model

import (
	"strings"
	"time"
)

const (
	FilterStatusActive = "active"
	FilterStatusFrozen = "frozen"
	FilterStatusReset  = "reset"
)

var filterTransitions = map[string]map[string]bool{
	FilterStatusActive: {FilterStatusFrozen: true, FilterStatusReset: true},
	FilterStatusFrozen: {FilterStatusActive: true},
	FilterStatusReset:  {},
}

func FilterCanTransition(from, to string) bool {
	if m, ok := filterTransitions[from]; ok {
		return m[to]
	}
	return false
}

type Filter struct {
	ID         string    `json:"id"`
	Name       string    `json:"name"`
	Capacity   int64     `json:"capacity"`
	FPBRate    float64   `json:"fpb_rate"`
	HashCount  int       `json:"hash_count"`
	BitSize    int64     `json:"bit_size"`
	ItemCount  int64     `json:"item_count"`
	BitmapHex  string    `json:"bitmap_hex,omitempty"`
	Status     string    `json:"status"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

func (f *Filter) Validate() error {
	f.Name = strings.TrimSpace(f.Name)
	if f.Name == "" {
		return NewValidationError("name", "过滤器名称不能为空")
	}
	if f.Capacity <= 0 {
		return NewValidationError("capacity", "容量必须大于 0")
	}
	if f.FPBRate <= 0 || f.FPBRate >= 1 {
		return NewValidationError("fpb_rate", "误判率必须在 (0,1) 之间")
	}
	if f.HashCount <= 0 {
		return NewValidationError("hash_count", "哈希次数必须大于 0")
	}
	if f.BitSize <= 0 {
		return NewValidationError("bit_size", "位数组大小必须大于 0")
	}
	if f.Status == "" {
		f.Status = FilterStatusActive
	}
	if f.Status != FilterStatusActive && f.Status != FilterStatusFrozen && f.Status != FilterStatusReset {
		return NewValidationError("status", "过滤器状态不合法")
	}
	return nil
}

type FilterFilter struct {
	Status  string
	Keyword string
}

func (ff FilterFilter) Match(f *Filter) bool {
	if ff.Status != "" && f.Status != ff.Status {
		return false
	}
	if ff.Keyword != "" {
		k := strings.ToLower(strings.TrimSpace(ff.Keyword))
		if k != "" && !strings.Contains(strings.ToLower(f.Name), k) {
			return false
		}
	}
	return true
}
