// Package store 定义数据访问接口与内存实现。
package store

import (
	"errors"

	"bloomfilter/internal/model"
)

var (
	ErrNotFound = errors.New("记录不存在")
	ErrConflict = errors.New("记录已存在或状态冲突")
)

// Store 聚合全部实体的数据访问方法，便于测试时替换实现。
type Store interface {
	CreateFilter(f *model.Filter) error
	GetFilter(id string) (*model.Filter, error)
	GetFilterByName(name string) (*model.Filter, error)
	ListFilters() []*model.Filter
	UpdateFilter(f *model.Filter) error
	DeleteFilter(id string) error

	CreateHashStrategy(h *model.HashStrategy) error
	GetHashStrategy(id string) (*model.HashStrategy, error)
	ListHashStrategies() []*model.HashStrategy
	UpdateHashStrategy(h *model.HashStrategy) error
	DeleteHashStrategy(id string) error

	CreateMembershipQuery(m *model.MembershipQuery) error
	GetMembershipQuery(id string) (*model.MembershipQuery, error)
	ListMembershipQueries() []*model.MembershipQuery
	DeleteMembershipQuery(id string) error
	DeleteMembershipQueriesByIDs(ids []string) error

	CreateFalsePositiveRecord(f *model.FalsePositiveRecord) error
	GetFalsePositiveRecord(id string) (*model.FalsePositiveRecord, error)
	ListFalsePositiveRecords() []*model.FalsePositiveRecord
	DeleteFalsePositiveRecord(id string) error
	DeleteFalsePositiveRecordsByIDs(ids []string) error

	CreateCapacityPlan(c *model.CapacityPlan) error
	GetCapacityPlan(id string) (*model.CapacityPlan, error)
	ListCapacityPlans() []*model.CapacityPlan
	DeleteCapacityPlan(id string) error

	CreateSnapshot(s *model.Snapshot) error
	GetSnapshot(id string) (*model.Snapshot, error)
	ListSnapshots() []*model.Snapshot
	DeleteSnapshot(id string) error
}
