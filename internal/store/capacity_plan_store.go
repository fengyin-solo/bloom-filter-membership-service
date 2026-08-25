package store

import (
	"bloomfilter/internal/model"
)

func (s *MemoryStore) CreateCapacityPlan(c *model.CapacityPlan) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.capacityPlans[c.ID] = c
	return nil
}

func (s *MemoryStore) GetCapacityPlan(id string) (*model.CapacityPlan, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	c, ok := s.capacityPlans[id]
	if !ok {
		return nil, ErrNotFound
	}
	return c, nil
}

func (s *MemoryStore) ListCapacityPlans() []*model.CapacityPlan {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.CapacityPlan, 0, len(s.capacityPlans))
	for _, c := range s.capacityPlans {
		list = append(list, c)
	}
	return list
}

func (s *MemoryStore) DeleteCapacityPlan(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.capacityPlans[id]; !ok {
		return ErrNotFound
	}
	delete(s.capacityPlans, id)
	return nil
}
