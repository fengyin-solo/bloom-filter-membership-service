package service

import (
	"math"
	"sort"
	"time"

	"bloomfilter/internal/model"
	"bloomfilter/pkg/idgen"
)

func (s *Service) CreateCapacityPlan(input model.CapacityPlan) (*model.CapacityPlan, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	if _, err := s.store.GetFilter(input.FilterID); err != nil {
		return nil, model.NewValidationError("filter_id", "关联过滤器不存在")
	}
	bits, hashes := model.ComputeCapacityPlan(input.ExpectedItems, input.TargetFPR)
	now := time.Now()
	c := &model.CapacityPlan{
		ID:                idgen.Hex(),
		FilterID:          input.FilterID,
		ExpectedItems:     input.ExpectedItems,
		TargetFPR:         input.TargetFPR,
		RecommendedBits:   bits,
		RecommendedHashes: hashes,
		CreatedAt:         now,
	}
	if err := s.store.CreateCapacityPlan(c); err != nil {
		return nil, err
	}
	return c, nil
}

func (s *Service) GetCapacityPlan(id string) (*model.CapacityPlan, error) {
	return s.store.GetCapacityPlan(id)
}

func (s *Service) ListCapacityPlans(filter model.CapacityPlanFilter, page, size int) ([]*model.CapacityPlan, int, error) {
	all := s.store.ListCapacityPlans()
	matched := make([]*model.CapacityPlan, 0, len(all))
	for _, c := range all {
		if filter.Match(c) {
			matched = append(matched, c)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].CreatedAt.After(matched[j].CreatedAt)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.CapacityPlan{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) DeleteCapacityPlan(id string) error {
	return s.store.DeleteCapacityPlan(id)
}

func (s *Service) ComputePlan(expectedItems int64, targetFPR float64) (int64, int, error) {
	if expectedItems <= 0 {
		return 0, 0, model.NewValidationError("expected_items", "预期元素数必须大于 0")
	}
	if math.IsNaN(targetFPR) || math.IsInf(targetFPR, 0) || targetFPR <= 0 || targetFPR >= 1 {
		return 0, 0, model.NewValidationError("target_fpr", "目标误判率必须在 (0,1) 之间")
	}
	bits, hashes := model.ComputeCapacityPlan(expectedItems, targetFPR)
	return bits, hashes, nil
}
