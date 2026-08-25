package handler

import (
	"net/http"
	"strconv"

	"bloomfilter/internal/model"
	"bloomfilter/pkg/httpx"
)

func (s *Server) registerMembershipQueryRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/membership-queries", s.createMembershipQuery)
	mux.HandleFunc("GET /api/membership-queries", s.listMembershipQueries)
	mux.HandleFunc("GET /api/membership-queries/{id}", s.getMembershipQuery)
	mux.HandleFunc("DELETE /api/membership-queries/{id}", s.deleteMembershipQuery)
	mux.HandleFunc("POST /api/membership-queries/batch-delete", s.batchDeleteMembershipQueries)
}

type createMembershipQueryRequest struct {
	FilterID string `json:"filter_id"`
	Key      string `json:"key"`
	Exists   bool   `json:"exists"`
}

func (s *Server) createMembershipQuery(w http.ResponseWriter, r *http.Request) {
	var req createMembershipQueryRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	m, err := s.svc.CreateMembershipQuery(model.MembershipQuery{FilterID: req.FilterID, Key: req.Key, Exists: req.Exists})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, m)
}

func (s *Server) listMembershipQueries(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.MembershipQueryFilter{
		FilterID: r.URL.Query().Get("filter_id"),
		Keyword:  r.URL.Query().Get("keyword"),
	}
	if v := r.URL.Query().Get("exists"); v != "" {
		b, _ := strconv.ParseBool(v)
		filter.Exists = &b
	}
	items, total, err := s.svc.ListMembershipQueries(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getMembershipQuery(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	m, err := s.svc.GetMembershipQuery(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, m)
}

func (s *Server) deleteMembershipQuery(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.svc.DeleteMembershipQuery(id); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}

type batchDeleteRequest struct {
	IDs []string `json:"ids"`
}

func (s *Server) batchDeleteMembershipQueries(w http.ResponseWriter, r *http.Request) {
	var req batchDeleteRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	n, err := s.svc.BatchDeleteMembershipQueries(req.IDs)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, map[string]interface{}{"deleted": n})
}
