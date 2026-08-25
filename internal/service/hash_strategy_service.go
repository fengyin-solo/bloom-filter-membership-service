package service

import (
	"sort"
	"time"

	"bloomfilter/internal/model"
	"bloomfilter/pkg/idgen"
)

func (s *Service) CreateHashStrategy(input model.HashStrategy) (*model.HashStrategy, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	now := time.Now()
	h := &model.HashStrategy{
		ID:        idgen.Hex(),
		Name:      input.Name,
		Algorithm: input.Algorithm,
		Seed:      input.Seed,
		CreatedAt: now,
	}
	if err := s.store.CreateHashStrategy(h); err != nil {
		return nil, err
	}
	return h, nil
}

func (s *Service) GetHashStrategy(id string) (*model.HashStrategy, error) {
	return s.store.GetHashStrategy(id)
}

func (s *Service) ListHashStrategies(filter model.HashStrategyFilter, page, size int) ([]*model.HashStrategy, int, error) {
	all := s.store.ListHashStrategies()
	matched := make([]*model.HashStrategy, 0, len(all))
	for _, h := range all {
		if filter.Match(h) {
			matched = append(matched, h)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].CreatedAt.After(matched[j].CreatedAt)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.HashStrategy{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) UpdateHashStrategy(id string, input model.HashStrategy) (*model.HashStrategy, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	h, err := s.store.GetHashStrategy(id)
	if err != nil {
		return nil, err
	}
	h.Name = input.Name
	h.Algorithm = input.Algorithm
	h.Seed = input.Seed
	if err := s.store.UpdateHashStrategy(h); err != nil {
		return nil, err
	}
	return h, nil
}

func (s *Service) DeleteHashStrategy(id string) error {
	return s.store.DeleteHashStrategy(id)
}
