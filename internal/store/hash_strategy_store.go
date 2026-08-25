package store

import (
	"bloomfilter/internal/model"
)

func (s *MemoryStore) CreateHashStrategy(h *model.HashStrategy) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, exist := range s.hashStrategies {
		if exist.Name == h.Name {
			return ErrConflict
		}
	}
	s.hashStrategies[h.ID] = h
	return nil
}

func (s *MemoryStore) GetHashStrategy(id string) (*model.HashStrategy, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	h, ok := s.hashStrategies[id]
	if !ok {
		return nil, ErrNotFound
	}
	return h, nil
}

func (s *MemoryStore) ListHashStrategies() []*model.HashStrategy {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.HashStrategy, 0, len(s.hashStrategies))
	for _, h := range s.hashStrategies {
		list = append(list, h)
	}
	return list
}

func (s *MemoryStore) UpdateHashStrategy(h *model.HashStrategy) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.hashStrategies[h.ID]; !ok {
		return ErrNotFound
	}
	for _, exist := range s.hashStrategies {
		if exist.ID != h.ID && exist.Name == h.Name {
			return ErrConflict
		}
	}
	s.hashStrategies[h.ID] = h
	return nil
}

func (s *MemoryStore) DeleteHashStrategy(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.hashStrategies[id]; !ok {
		return ErrNotFound
	}
	delete(s.hashStrategies, id)
	return nil
}
