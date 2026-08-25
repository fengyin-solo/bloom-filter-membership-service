package service

import (
	"sort"
	"time"

	"bloomfilter/internal/model"
	"bloomfilter/pkg/idgen"
)

func (s *Service) CreateSnapshot(input model.Snapshot) (*model.Snapshot, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	if _, err := s.store.GetFilter(input.FilterID); err != nil {
		return nil, model.NewValidationError("filter_id", "关联过滤器不存在")
	}
	now := time.Now()
	sn := &model.Snapshot{
		ID:         idgen.Hex(),
		FilterID:   input.FilterID,
		BitmapHex:  input.BitmapHex,
		ItemCount:  input.ItemCount,
		ExportedAt: now,
	}
	if err := s.store.CreateSnapshot(sn); err != nil {
		return nil, err
	}
	return sn, nil
}

func (s *Service) GetSnapshot(id string) (*model.Snapshot, error) {
	return s.store.GetSnapshot(id)
}

func (s *Service) ListSnapshots(filter model.SnapshotFilter, page, size int) ([]*model.Snapshot, int, error) {
	all := s.store.ListSnapshots()
	matched := make([]*model.Snapshot, 0, len(all))
	for _, sn := range all {
		if filter.Match(sn) {
			matched = append(matched, sn)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].ExportedAt.After(matched[j].ExportedAt)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.Snapshot{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) DeleteSnapshot(id string) error {
	return s.store.DeleteSnapshot(id)
}

func (s *Service) ExportSnapshot(filterID string) (*model.Snapshot, error) {
	f, err := s.store.GetFilter(filterID)
	if err != nil {
		return nil, err
	}
	sn := &model.Snapshot{
		ID:         idgen.Hex(),
		FilterID:   filterID,
		BitmapHex:  "",
		ItemCount:  f.ItemCount,
		ExportedAt: time.Now(),
	}
	if err := s.store.CreateSnapshot(sn); err != nil {
		return nil, err
	}
	return sn, nil
}
