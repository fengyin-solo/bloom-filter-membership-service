package model

import (
	"math"
	"time"
)

type CapacityPlan struct {
	ID                string    `json:"id"`
	FilterID          string    `json:"filter_id"`
	ExpectedItems     int64     `json:"expected_items"`
	TargetFPR         float64   `json:"target_fpr"`
	RecommendedBits   int64     `json:"recommended_bits"`
	RecommendedHashes int       `json:"recommended_hashes"`
	CreatedAt         time.Time `json:"created_at"`
}

func (c *CapacityPlan) Validate() error {
	if c.FilterID == "" {
		return NewValidationError("filter_id", "过滤器 ID 不能为空")
	}
	if c.ExpectedItems <= 0 {
		return NewValidationError("expected_items", "预期元素数必须大于 0")
	}
	if math.IsNaN(c.TargetFPR) || math.IsInf(c.TargetFPR, 0) || c.TargetFPR <= 0 || c.TargetFPR >= 1 {
		return NewValidationError("target_fpr", "目标误判率必须在 (0,1) 之间")
	}
	return nil
}

func ComputeCapacityPlan(expectedItems int64, targetFPR float64) (bits int64, hashes int) {
	n := float64(expectedItems)
	p := targetFPR
	m := -n * math.Log(p) / (math.Ln2 * math.Ln2)
	k := m / n * math.Ln2
	if m < 1 {
		m = 1
	}
	if k < 1 {
		k = 1
	}
	return int64(math.Ceil(m)), int(math.Ceil(k))
}

type CapacityPlanFilter struct {
	FilterID string
}

func (cf CapacityPlanFilter) Match(c *CapacityPlan) bool {
	if cf.FilterID != "" && c.FilterID != cf.FilterID {
		return false
	}
	return true
}
