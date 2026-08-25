package store

import (
	"sync"

	"bloomfilter/internal/model"
)

type MemoryStore struct {
	mu                    sync.RWMutex
	filters               map[string]*model.Filter
	hashStrategies        map[string]*model.HashStrategy
	membershipQueries     map[string]*model.MembershipQuery
	falsePositiveRecords  map[string]*model.FalsePositiveRecord
	capacityPlans         map[string]*model.CapacityPlan
	snapshots             map[string]*model.Snapshot
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		filters:              make(map[string]*model.Filter),
		hashStrategies:       make(map[string]*model.HashStrategy),
		membershipQueries:    make(map[string]*model.MembershipQuery),
		falsePositiveRecords: make(map[string]*model.FalsePositiveRecord),
		capacityPlans:        make(map[string]*model.CapacityPlan),
		snapshots:            make(map[string]*model.Snapshot),
	}
}

var _ Store = (*MemoryStore)(nil)
