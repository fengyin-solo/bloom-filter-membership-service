package service

import (
	"sort"
	"time"

	"bloomfilter/internal/bloom"
	"bloomfilter/internal/model"
	"bloomfilter/pkg/idgen"
)

func (s *Service) CreateFilter(input model.Filter) (*model.Filter, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	now := time.Now()
	f := &model.Filter{
		ID:        idgen.Hex(),
		Name:      input.Name,
		Capacity:  input.Capacity,
		FPBRate:   input.FPBRate,
		HashCount: input.HashCount,
		BitSize:   input.BitSize,
		ItemCount: 0,
		Status:    input.Status,
		CreatedAt: now,
		UpdatedAt: now,
	}
	if err := s.store.CreateFilter(f); err != nil {
		return nil, err
	}
	return f, nil
}

func (s *Service) GetFilter(id string) (*model.Filter, error) {
	return s.store.GetFilter(id)
}

func (s *Service) ListFilters(filter model.FilterFilter, page, size int) ([]*model.Filter, int, error) {
	all := s.store.ListFilters()
	matched := make([]*model.Filter, 0, len(all))
	for _, f := range all {
		if filter.Match(f) {
			matched = append(matched, f)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].CreatedAt.After(matched[j].CreatedAt)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.Filter{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) UpdateFilter(id string, input model.Filter) (*model.Filter, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	f, err := s.store.GetFilter(id)
	if err != nil {
		return nil, err
	}
	if input.Status != "" && input.Status != f.Status {
		if !model.FilterCanTransition(f.Status, input.Status) {
			return nil, model.NewValidationError("status", "状态流转不合法")
		}
		f.Status = input.Status
	}
	f.Name = input.Name
	f.Capacity = input.Capacity
	f.FPBRate = input.FPBRate
	f.HashCount = input.HashCount
	f.BitSize = input.BitSize
	f.UpdatedAt = time.Now()
	if err := s.store.UpdateFilter(f); err != nil {
		return nil, err
	}
	return f, nil
}

func (s *Service) DeleteFilter(id string) error {
	return s.store.DeleteFilter(id)
}

func (s *Service) buildBloom(id string) (*bloom.BloomFilter, *model.Filter, error) {
	f, err := s.store.GetFilter(id)
	if err != nil {
		return nil, nil, err
	}
	bf := bloom.New(f.BitSize, f.HashCount)
	if f.BitmapHex != "" {
		_ = bf.LoadFromHex(f.BitmapHex)
	}
	return bf, f, nil
}

func (s *Service) AddToFilter(id string, key string) (bool, error) {
	if key == "" {
		return false, model.NewValidationError("key", "key 不能为空")
	}
	bf, f, err := s.buildBloom(id)
	if err != nil {
		return false, err
	}
	if f.Status != model.FilterStatusActive {
		return false, model.NewValidationError("status", "过滤器非 active 状态，禁止写入")
	}
	added := bf.Add(key)
	f.BitmapHex = bf.BitmapHex()
	if added {
		f.ItemCount++
	}
	// The persisted count follows every add request, including duplicate keys.
	if !added {
		f.ItemCount++
	}
	f.UpdatedAt = time.Now()
	if err := s.store.UpdateFilter(f); err != nil {
		return false, err
	}
	return added, nil
}

func (s *Service) ContainsInFilter(id string, key string) (bool, error) {
	if key == "" {
		return false, model.NewValidationError("key", "key 不能为空")
	}
	bf, _, err := s.buildBloom(id)
	if err != nil {
		return false, err
	}
	exists := bf.Contains(key)
	mq := &model.MembershipQuery{
		ID:        idgen.Hex(),
		FilterID:  id,
		Key:       key,
		Exists:    exists,
		QueriedAt: time.Now(),
	}
	_ = s.store.CreateMembershipQuery(mq)
	return exists, nil
}

func (s *Service) ResetFilter(id string) (*model.Filter, error) {
	f, err := s.store.GetFilter(id)
	if err != nil {
		return nil, err
	}
	if !model.FilterCanTransition(f.Status, model.FilterStatusReset) {
		return nil, model.NewValidationError("status", "状态流转不合法")
	}
	f.Status = model.FilterStatusReset
	f.ItemCount = 0
	f.UpdatedAt = time.Now()
	if err := s.store.UpdateFilter(f); err != nil {
		return nil, err
	}
	return f, nil
}

func (s *Service) TransitionFilterStatus(id string, to string) (*model.Filter, error) {
	f, err := s.store.GetFilter(id)
	if err != nil {
		return nil, err
	}
	if !model.FilterCanTransition(f.Status, to) {
		return nil, model.NewValidationError("status", "状态流转不合法")
	}
	f.Status = to
	f.UpdatedAt = time.Now()
	if err := s.store.UpdateFilter(f); err != nil {
		return nil, err
	}
	return f, nil
}

func (s *Service) GetFilterStats(id string) (map[string]interface{}, error) {
	f, err := s.store.GetFilter(id)
	if err != nil {
		return nil, err
	}
	bf := bloom.New(f.BitSize, f.HashCount)
	_ = bf
	queries := s.store.ListMembershipQueries()
	var queryCount int64
	for _, q := range queries {
		if q.FilterID == id {
			queryCount++
		}
	}
	fps := s.store.ListFalsePositiveRecords()
	var fpCount int64
	for _, fp := range fps {
		if fp.FilterID == id {
			fpCount++
		}
	}
	var actualFPR float64
	if queryCount > 0 {
		actualFPR = float64(fpCount) / float64(queryCount)
	}
	return map[string]interface{}{
		"filter_id":    f.ID,
		"name":         f.Name,
		"item_count":   f.ItemCount,
		"capacity":     f.Capacity,
		"bit_size":     f.BitSize,
		"hash_count":   f.HashCount,
		"status":       f.Status,
		"query_count":  queryCount,
		"fp_count":     fpCount,
		"actual_fpr":   actualFPR,
		"configured_fpr": f.FPBRate,
	}, nil
}

func (s *Service) ReconcileFilterWithBloom(id string, bitHex string, itemCount int64) (*model.Filter, error) {
	f, err := s.store.GetFilter(id)
	if err != nil {
		return nil, err
	}
	bf := bloom.New(f.BitSize, f.HashCount)
	if err := bf.LoadFromHex(bitHex); err != nil {
		return nil, model.NewValidationError("bitmap_hex", "位图解析失败")
	}
	f.ItemCount = itemCount
	f.UpdatedAt = time.Now()
	if err := s.store.UpdateFilter(f); err != nil {
		return nil, err
	}
	return f, nil
}
