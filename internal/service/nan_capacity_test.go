package service

import (
	"math"
	"testing"
	"bloomfilter/internal/config"
	"bloomfilter/internal/store"
	"bloomfilter/pkg/logger"
)

func TestComputePlanRejectsNaNFPR(t *testing.T) {
	svc := New(store.NewMemoryStore(), logger.NewLevel(logger.LevelError), &config.Config{MaxPageSize: 100})
	if _, _, err := svc.ComputePlan(100, math.NaN()); err == nil { t.Fatalf("NaN target false positive rate was accepted") }
}
