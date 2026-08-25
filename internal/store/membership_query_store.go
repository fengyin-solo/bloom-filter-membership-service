package store

import (
	"bloomfilter/internal/model"
)

func (s *MemoryStore) CreateMembershipQuery(m *model.MembershipQuery) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.membershipQueries[m.ID] = m
	return nil
}

func (s *MemoryStore) GetMembershipQuery(id string) (*model.MembershipQuery, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	m, ok := s.membershipQueries[id]
	if !ok {
		return nil, ErrNotFound
	}
	return m, nil
}

func (s *MemoryStore) ListMembershipQueries() []*model.MembershipQuery {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.MembershipQuery, 0, len(s.membershipQueries))
	for _, m := range s.membershipQueries {
		list = append(list, m)
	}
	return list
}

func (s *MemoryStore) DeleteMembershipQuery(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.membershipQueries[id]; !ok {
		return ErrNotFound
	}
	delete(s.membershipQueries, id)
	return nil
}

func (s *MemoryStore) DeleteMembershipQueriesByIDs(ids []string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, id := range ids {
		delete(s.membershipQueries, id)
	}
	return nil
}
