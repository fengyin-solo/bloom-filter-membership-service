package service

import (
	"math"
	"testing"
	"bloomfilter/internal/config"
	"bloomfilter/internal/model"
	"bloomfilter/internal/store"
	"bloomfilter/pkg/logger"
)

func TestFilterStatsReportsFalsePositiveRate(t *testing.T) {
	svc := New(store.NewMemoryStore(), logger.NewLevel(logger.LevelError), &config.Config{MaxPageSize: 100})
	f, err := svc.CreateFilter(model.Filter{Name: "stats-filter", Capacity: 10, FPBRate: 0.01, HashCount: 3, BitSize: 128})
	if err != nil { t.Fatalf("create filter failed: %v", err) }
	for _, key := range []string{"known", "unknown"} {
		if _, err = svc.CreateMembershipQuery(model.MembershipQuery{FilterID: f.ID, Key: key, Exists: key == "known"}); err != nil { t.Fatalf("create membership query failed: %v", err) }
	}
	if _, err = svc.CreateFalsePositiveRecord(model.FalsePositiveRecord{FilterID: f.ID, Key: "unknown", Reason: "collision"}); err != nil { t.Fatalf("create false positive failed: %v", err) }
	stats, err := svc.GetFilterStats(f.ID)
	if err != nil { t.Fatalf("read filter stats failed: %v", err) }
	if got := stats["actual_fpr"].(float64); math.Abs(got-0.5) > 1e-9 { t.Fatalf("false positive rate is %v, want 0.5", got) }
}
