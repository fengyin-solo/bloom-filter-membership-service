package model

import (
	"strings"
	"time"
)

type FalsePositiveRecord struct {
	ID         string    `json:"id"`
	FilterID   string    `json:"filter_id"`
	Key        string    `json:"key"`
	StrategyID string    `json:"strategy_id"`
	Reason     string    `json:"reason"`
	DetectedAt time.Time `json:"detected_at"`
}

func (f *FalsePositiveRecord) Validate() error {
	f.Key = strings.TrimSpace(f.Key)
	f.Reason = strings.TrimSpace(f.Reason)
	if f.FilterID == "" {
		return NewValidationError("filter_id", "过滤器 ID 不能为空")
	}
	if f.Key == "" {
		return NewValidationError("key", "键不能为空")
	}
	return nil
}

type FalsePositiveRecordFilter struct {
	FilterID string
	Keyword  string
}

func (ff FalsePositiveRecordFilter) Match(f *FalsePositiveRecord) bool {
	if ff.FilterID != "" && f.FilterID != ff.FilterID {
		return false
	}
	if ff.Keyword != "" {
		k := strings.ToLower(strings.TrimSpace(ff.Keyword))
		if k != "" && !strings.Contains(strings.ToLower(f.Key), k) && !strings.Contains(strings.ToLower(f.Reason), k) {
			return false
		}
	}
	return true
}
