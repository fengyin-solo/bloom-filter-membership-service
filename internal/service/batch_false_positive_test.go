package service

import (
	"testing"
	"bloomfilter/internal/config"
	"bloomfilter/internal/model"
	"bloomfilter/internal/store"
	"bloomfilter/pkg/logger"
)

type strictFalsePositiveDeleteStore struct{ store.Store }

func (s *strictFalsePositiveDeleteStore) DeleteFalsePositiveRecordsByIDs(ids []string) error {
	for _, id := range ids {
		if _, err := s.Store.GetFalsePositiveRecord(id); err != nil { return err }
	}
	return s.Store.DeleteFalsePositiveRecordsByIDs(ids)
}

func TestBatchDeleteFalsePositivesIsAtomicOnMissingID(t *testing.T) {
	base := store.NewMemoryStore()
	svc := New(&strictFalsePositiveDeleteStore{Store: base}, logger.NewLevel(logger.LevelError), &config.Config{MaxPageSize: 100})
	f, err := svc.CreateFilter(model.Filter{Name: "false-positive-filter", Capacity: 10, FPBRate: 0.01, HashCount: 3, BitSize: 128})
	if err != nil { t.Fatalf("create filter failed: %v", err) }
	record, err := svc.CreateFalsePositiveRecord(model.FalsePositiveRecord{FilterID: f.ID, Key: "keep-record", Reason: "collision"})
	if err != nil { t.Fatalf("create false positive failed: %v", err) }
	if _, err = svc.BatchDeleteFalsePositiveRecords([]string{record.ID, "missing-record"}); err == nil { t.Fatalf("missing record did not fail batch deletion") }
	if _, err = svc.GetFalsePositiveRecord(record.ID); err != nil { t.Fatalf("valid false positive record was deleted before validation: %v", err) }
}
