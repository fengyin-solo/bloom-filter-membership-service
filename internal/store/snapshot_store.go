package store

import (
	"bloomfilter/internal/model"
)

func (s *MemoryStore) CreateSnapshot(sn *model.Snapshot) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.snapshots[sn.ID] = sn
	return nil
}

func (s *MemoryStore) GetSnapshot(id string) (*model.Snapshot, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	sn, ok := s.snapshots[id]
	if !ok {
		return nil, ErrNotFound
	}
	return sn, nil
}

func (s *MemoryStore) ListSnapshots() []*model.Snapshot {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Snapshot, 0, len(s.snapshots))
	for _, sn := range s.snapshots {
		list = append(list, sn)
	}
	return list
}

func (s *MemoryStore) DeleteSnapshot(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.snapshots[id]; !ok {
		return ErrNotFound
	}
	delete(s.snapshots, id)
	return nil
}
