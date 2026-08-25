package model

import (
	"strings"
	"time"
)

type Snapshot struct {
	ID         string    `json:"id"`
	FilterID   string    `json:"filter_id"`
	BitmapHex  string    `json:"bitmap_hex"`
	ItemCount  int64     `json:"item_count"`
	ExportedAt time.Time `json:"exported_at"`
}

func (s *Snapshot) Validate() error {
	s.BitmapHex = strings.TrimSpace(s.BitmapHex)
	if s.FilterID == "" {
		return NewValidationError("filter_id", "过滤器 ID 不能为空")
	}
	if s.BitmapHex == "" {
		return NewValidationError("bitmap_hex", "位图数据不能为空")
	}
	return nil
}

type SnapshotFilter struct {
	FilterID string
}

func (sf SnapshotFilter) Match(s *Snapshot) bool {
	if sf.FilterID != "" && s.FilterID != sf.FilterID {
		return false
	}
	return true
}
