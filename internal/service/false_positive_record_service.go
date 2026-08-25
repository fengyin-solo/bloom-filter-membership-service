package service

import (
	"sort"
	"time"

	"bloomfilter/internal/model"
	"bloomfilter/pkg/idgen"
)

func (s *Service) CreateFalsePositiveRecord(input model.FalsePositiveRecord) (*model.FalsePositiveRecord, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	if _, err := s.store.GetFilter(input.FilterID); err != nil {
		return nil, model.NewValidationError("filter_id", "关联过滤器不存在")
	}
	if input.StrategyID != "" {
		if _, err := s.store.GetHashStrategy(input.StrategyID); err != nil {
			return nil, model.NewValidationError("strategy_id", "关联哈希策略不存在")
		}
	}
	now := time.Now()
	f := &model.FalsePositiveRecord{
		ID:         idgen.Hex(),
		FilterID:   input.FilterID,
		Key:        input.Key,
		StrategyID: input.StrategyID,
		Reason:     input.Reason,
		DetectedAt: now,
	}
	if err := s.store.CreateFalsePositiveRecord(f); err != nil {
		return nil, err
	}
	return f, nil
}

func (s *Service) GetFalsePositiveRecord(id string) (*model.FalsePositiveRecord, error) {
	return s.store.GetFalsePositiveRecord(id)
}

func (s *Service) ListFalsePositiveRecords(filter model.FalsePositiveRecordFilter, page, size int) ([]*model.FalsePositiveRecord, int, error) {
	all := s.store.ListFalsePositiveRecords()
	matched := make([]*model.FalsePositiveRecord, 0, len(all))
	for _, f := range all {
		if filter.Match(f) {
			matched = append(matched, f)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].DetectedAt.After(matched[j].DetectedAt)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.FalsePositiveRecord{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) DeleteFalsePositiveRecord(id string) error {
	return s.store.DeleteFalsePositiveRecord(id)
}

func (s *Service) BatchDeleteFalsePositiveRecords(ids []string) (int, error) {
	if len(ids) == 0 {
		return 0, model.NewValidationError("ids", "ID 列表不能为空")
	}
	// 先校验全部 ID 是否存在，遇到任意不存在的 ID 立即返回错误，
	// 避免已删除部分有效记录后才发现无效 ID，导致数据无法保持原样。
	for _, id := range ids {
		if _, err := s.store.GetFalsePositiveRecord(id); err != nil {
			return 0, err
		}
	}
	if err := s.store.DeleteFalsePositiveRecordsByIDs(ids); err != nil {
		return 0, err
	}
	return len(ids), nil
}

func (s *Service) CountFalsePositiveByFilter(filterID string) int64 {
	all := s.store.ListFalsePositiveRecords()
	var c int64
	for _, f := range all {
		if f.FilterID == filterID {
			c++
		}
	}
	return c
}
