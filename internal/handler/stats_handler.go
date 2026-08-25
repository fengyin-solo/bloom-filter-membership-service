package handler

import (
	"net/http"
	"sort"

	"bloomfilter/internal/model"
	"bloomfilter/pkg/httpx"
)

func (s *Server) registerStatsRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/stats/overview", s.statsOverview)
}

func (s *Server) statsOverview(w http.ResponseWriter, r *http.Request) {
	filters, _, err := s.svc.ListFilters(model.FilterFilter{}, 1, 10000)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	if len(filters) == 0 {
		httpx.OK(w, map[string]interface{}{
			"filter_groups": map[string]int{},
			"total_items":   0,
			"total_queries": 0,
			"overall_fpr":   0,
			"top_filters":   []map[string]interface{}{},
		})
		return
	}
	groups := make(map[string]int)
	var totalItems int64
	var totalQueries int64
	for _, f := range filters {
		groups[f.Status]++
		totalItems += f.ItemCount
	}
	queries, _, err := s.svc.ListMembershipQueries(model.MembershipQueryFilter{}, 1, 10000)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	for range queries {
		totalQueries++
	}
	fps, _, err := s.svc.ListFalsePositiveRecords(model.FalsePositiveRecordFilter{}, 1, 10000)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	var fpCount int64
	for range fps {
		fpCount++
	}
	var overallFPR float64
	if totalQueries > 0 {
		overallFPR = float64(fpCount) / float64(totalQueries)
	}
	type filterScore struct {
		f     *model.Filter
		score int64
	}
	scores := make([]filterScore, 0, len(filters))
	for _, f := range filters {
		scores = append(scores, filterScore{f: f, score: f.ItemCount})
	}
	sort.Slice(scores, func(i, j int) bool {
		return scores[i].score > scores[j].score
	})
	topN := 5
	if len(scores) < topN {
		topN = len(scores)
	}
	topFilters := make([]map[string]interface{}, 0, topN)
	for i := 0; i < topN; i++ {
		f := scores[i].f
		topFilters = append(topFilters, map[string]interface{}{
			"id":         f.ID,
			"name":       f.Name,
			"item_count": f.ItemCount,
			"status":     f.Status,
		})
	}
	httpx.OK(w, map[string]interface{}{
		"filter_groups": groups,
		"total_items":   totalItems,
		"total_queries": totalQueries,
		"overall_fpr":   overallFPR,
		"top_filters":   topFilters,
	})
}
