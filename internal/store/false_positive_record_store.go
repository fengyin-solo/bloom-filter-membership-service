package store

import (
	"bloomfilter/internal/model"
)

func (s *MemoryStore) CreateFalsePositiveRecord(f *model.FalsePositiveRecord) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.falsePositiveRecords[f.ID] = f
	return nil
}

func (s *MemoryStore) GetFalsePositiveRecord(id string) (*model.FalsePositiveRecord, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	f, ok := s.falsePositiveRecords[id]
	if !ok {
		return nil, ErrNotFound
	}
	return f, nil
}

func (s *MemoryStore) ListFalsePositiveRecords() []*model.FalsePositiveRecord {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.FalsePositiveRecord, 0, len(s.falsePositiveRecords))
	for _, f := range s.falsePositiveRecords {
		list = append(list, f)
	}
	return list
}

func (s *MemoryStore) DeleteFalsePositiveRecord(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.falsePositiveRecords[id]; !ok {
		return ErrNotFound
	}
	delete(s.falsePositiveRecords, id)
	return nil
}

func (s *MemoryStore) DeleteFalsePositiveRecordsByIDs(ids []string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, id := range ids {
		delete(s.falsePositiveRecords, id)
	}
	return nil
}
