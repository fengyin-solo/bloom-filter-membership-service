package model

import (
	"strings"
	"time"
)

type MembershipQuery struct {
	ID        string    `json:"id"`
	FilterID  string    `json:"filter_id"`
	Key       string    `json:"key"`
	Exists    bool      `json:"exists"`
	QueriedAt time.Time `json:"queried_at"`
}

func (m *MembershipQuery) Validate() error {
	m.Key = strings.TrimSpace(m.Key)
	if m.FilterID == "" {
		return NewValidationError("filter_id", "过滤器 ID 不能为空")
	}
	if m.Key == "" {
		return NewValidationError("key", "查询键不能为空")
	}
	return nil
}

type MembershipQueryFilter struct {
	FilterID string
	Exists   *bool
	Keyword  string
}

func (mf MembershipQueryFilter) Match(m *MembershipQuery) bool {
	if mf.FilterID != "" && m.FilterID != mf.FilterID {
		return false
	}
	if mf.Exists != nil && m.Exists != *mf.Exists {
		return false
	}
	if mf.Keyword != "" {
		k := strings.ToLower(strings.TrimSpace(mf.Keyword))
		if k != "" && !strings.Contains(strings.ToLower(m.Key), k) {
			return false
		}
	}
	return true
}
