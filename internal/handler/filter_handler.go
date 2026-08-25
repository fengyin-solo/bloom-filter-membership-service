package handler

import (
	"net/http"

	"bloomfilter/internal/model"
	"bloomfilter/pkg/httpx"
)

func (s *Server) registerFilterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/filters", s.createFilter)
	mux.HandleFunc("GET /api/filters", s.listFilters)
	mux.HandleFunc("GET /api/filters/{id}", s.getFilter)
	mux.HandleFunc("PUT /api/filters/{id}", s.updateFilter)
	mux.HandleFunc("DELETE /api/filters/{id}", s.deleteFilter)
	mux.HandleFunc("POST /api/filters/{id}/add", s.addToFilter)
	mux.HandleFunc("POST /api/filters/{id}/contains", s.containsInFilter)
	mux.HandleFunc("POST /api/filters/{id}/reset", s.resetFilter)
	mux.HandleFunc("POST /api/filters/{id}/transition", s.transitionFilter)
	mux.HandleFunc("GET /api/filters/{id}/stats", s.getFilterStats)
}

type createFilterRequest struct {
	Name      string  `json:"name"`
	Capacity  int64   `json:"capacity"`
	FPBRate   float64 `json:"fpb_rate"`
	HashCount int     `json:"hash_count"`
	BitSize   int64   `json:"bit_size"`
}

func (s *Server) createFilter(w http.ResponseWriter, r *http.Request) {
	var req createFilterRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	f, err := s.svc.CreateFilter(model.Filter{Name: req.Name, Capacity: req.Capacity, FPBRate: req.FPBRate, HashCount: req.HashCount, BitSize: req.BitSize})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, f)
}

func (s *Server) listFilters(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.FilterFilter{
		Status:  r.URL.Query().Get("status"),
		Keyword: r.URL.Query().Get("keyword"),
	}
	items, total, err := s.svc.ListFilters(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getFilter(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	f, err := s.svc.GetFilter(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, f)
}

type updateFilterRequest struct {
	Name      string  `json:"name"`
	Capacity  int64   `json:"capacity"`
	FPBRate   float64 `json:"fpb_rate"`
	HashCount int     `json:"hash_count"`
	BitSize   int64   `json:"bit_size"`
	Status    string  `json:"status"`
}

func (s *Server) updateFilter(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req updateFilterRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	f, err := s.svc.UpdateFilter(id, model.Filter{Name: req.Name, Capacity: req.Capacity, FPBRate: req.FPBRate, HashCount: req.HashCount, BitSize: req.BitSize, Status: req.Status})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, f)
}

func (s *Server) deleteFilter(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.svc.DeleteFilter(id); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}

type addToFilterRequest struct {
	Key string `json:"key"`
}

func (s *Server) addToFilter(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req addToFilterRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	added, err := s.svc.AddToFilter(id, req.Key)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, map[string]interface{}{"added": added})
}

type containsRequest struct {
	Key string `json:"key"`
}

func (s *Server) containsInFilter(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req containsRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	exists, err := s.svc.ContainsInFilter(id, req.Key)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, map[string]interface{}{"exists": exists})
}

func (s *Server) resetFilter(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	f, err := s.svc.ResetFilter(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, f)
}

type transitionRequest struct {
	To string `json:"to"`
}

func (s *Server) transitionFilter(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req transitionRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	f, err := s.svc.TransitionFilterStatus(id, req.To)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, f)
}

func (s *Server) getFilterStats(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	stats, err := s.svc.GetFilterStats(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, stats)
}
