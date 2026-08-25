package service

import (
	"testing"
	"bloomfilter/internal/config"
	"bloomfilter/internal/model"
	"bloomfilter/internal/store"
	"bloomfilter/pkg/logger"
)

func TestDuplicateMemberDoesNotIncreaseItemCount(t *testing.T) {
	svc := New(store.NewMemoryStore(), logger.NewLevel(logger.LevelError), &config.Config{MaxPageSize: 100})
	f, err := svc.CreateFilter(model.Filter{Name: "count-filter", Capacity: 10, FPBRate: 0.01, HashCount: 3, BitSize: 128})
	if err != nil { t.Fatalf("create filter failed: %v", err) }
	if _, err = svc.AddToFilter(f.ID, "same-member"); err != nil { t.Fatalf("first add failed: %v", err) }
	if _, err = svc.AddToFilter(f.ID, "same-member"); err != nil { t.Fatalf("duplicate add failed: %v", err) }
	got, err := svc.GetFilter(f.ID)
	if err != nil { t.Fatalf("read filter failed: %v", err) }
	if got.ItemCount != 1 { t.Fatalf("duplicate member changed item count to %d", got.ItemCount) }
}
