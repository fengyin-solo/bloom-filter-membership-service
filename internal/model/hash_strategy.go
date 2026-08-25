package model

import (
	"strings"
	"time"
)

const (
	AlgoMurmur3 = "murmur3"
	AlgoFNV1a   = "fnv1a"
	AlgoSHA256  = "sha256"
)

type HashStrategy struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Algorithm string    `json:"algorithm"`
	Seed      int64     `json:"seed"`
	CreatedAt time.Time `json:"created_at"`
}

func (h *HashStrategy) Validate() error {
	h.Name = strings.TrimSpace(h.Name)
	if h.Name == "" {
		return NewValidationError("name", "策略名称不能为空")
	}
	if h.Algorithm == "" {
		return NewValidationError("algorithm", "算法不能为空")
	}
	if h.Algorithm != AlgoMurmur3 && h.Algorithm != AlgoFNV1a && h.Algorithm != AlgoSHA256 {
		return NewValidationError("algorithm", "算法不合法")
	}
	return nil
}

type HashStrategyFilter struct {
	Algorithm string
	Keyword   string
}

func (hf HashStrategyFilter) Match(h *HashStrategy) bool {
	if hf.Algorithm != "" && h.Algorithm != hf.Algorithm {
		return false
	}
	if hf.Keyword != "" {
		k := strings.ToLower(strings.TrimSpace(hf.Keyword))
		if k != "" && !strings.Contains(strings.ToLower(h.Name), k) {
			return false
		}
	}
	return true
}
