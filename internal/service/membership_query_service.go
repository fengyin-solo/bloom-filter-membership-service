package service

import (
	"sort"
	"time"

	"bloomfilter/internal/model"
	"bloomfilter/internal/store"
	"bloomfilter/pkg/idgen"
)

func (s *Service) CreateMembershipQuery(input model.MembershipQuery) (*model.MembershipQuery, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	if _, err := s.store.GetFilter(input.FilterID); err != nil {
		return nil, model.NewValidationError("filter_id", "关联过滤器不存在")
	}
	now := time.Now()
	m := &model.MembershipQuery{
		ID:        idgen.Hex(),
		FilterID:  input.FilterID,
		Key:       input.Key,
		Exists:    input.Exists,
		QueriedAt: now,
	}
	if err := s.store.CreateMembershipQuery(m); err != nil {
		return nil, err
	}
	return m, nil
}

func (s *Service) GetMembershipQuery(id string) (*model.MembershipQuery, error) {
	return s.store.GetMembershipQuery(id)
}

func (s *Service) ListMembershipQueries(filter model.MembershipQueryFilter, page, size int) ([]*model.MembershipQuery, int, error) {
	all := s.store.ListMembershipQueries()
	matched := make([]*model.MembershipQuery, 0, len(all))
	for _, m := range all {
		if filter.Match(m) {
			matched = append(matched, m)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].QueriedAt.After(matched[j].QueriedAt)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.MembershipQuery{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) DeleteMembershipQuery(id string) error {
	return s.store.DeleteMembershipQuery(id)
}

func (s *Service) BatchDeleteMembershipQueries(ids []string) (int, error) {
	if len(ids) == 0 {
		return 0, model.NewValidationError("ids", "ID 列表不能为空")
	}
	for _, id := range ids {
		if _, err := s.store.GetMembershipQuery(id); err != nil {
			return 0, err
		}
	}
	if err := s.store.DeleteMembershipQueriesByIDs(ids); err != nil {
		return 0, err
	}
	return len(ids), nil
}

func (s *Service) CountMembershipQueriesByFilter(filterID string) int64 {
	all := s.store.ListMembershipQueries()
	var c int64
	for _, m := range all {
		if m.FilterID == filterID {
			c++
		}
	}
	return c
}

func (s *Service) CountMembershipQueriesByFilterAndExists(filterID string, exists bool) int64 {
	all := s.store.ListMembershipQueries()
	var c int64
	for _, m := range all {
		if m.FilterID == filterID && m.Exists == exists {
			c++
		}
	}
	return c
}

func (s *Service) EnsureMembershipQueryIndex() {
}

var _ = store.ErrNotFound
