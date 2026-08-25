package handler

import (
	"net/http"

	"bloomfilter/internal/model"
	"bloomfilter/pkg/httpx"
)

func (s *Server) registerCapacityPlanRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/capacity-plans", s.createCapacityPlan)
	mux.HandleFunc("GET /api/capacity-plans", s.listCapacityPlans)
	mux.HandleFunc("GET /api/capacity-plans/{id}", s.getCapacityPlan)
	mux.HandleFunc("DELETE /api/capacity-plans/{id}", s.deleteCapacityPlan)
	mux.HandleFunc("POST /api/capacity-plans/compute", s.computeCapacityPlan)
}

type createCapacityPlanRequest struct {
	FilterID      string  `json:"filter_id"`
	ExpectedItems int64   `json:"expected_items"`
	TargetFPR     float64 `json:"target_fpr"`
}

func (s *Server) createCapacityPlan(w http.ResponseWriter, r *http.Request) {
	var req createCapacityPlanRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	c, err := s.svc.CreateCapacityPlan(model.CapacityPlan{FilterID: req.FilterID, ExpectedItems: req.ExpectedItems, TargetFPR: req.TargetFPR})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, c)
}

func (s *Server) listCapacityPlans(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.CapacityPlanFilter{
		FilterID: r.URL.Query().Get("filter_id"),
	}
	items, total, err := s.svc.ListCapacityPlans(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getCapacityPlan(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	c, err := s.svc.GetCapacityPlan(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, c)
}

func (s *Server) deleteCapacityPlan(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.svc.DeleteCapacityPlan(id); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}

type computeCapacityPlanRequest struct {
	ExpectedItems int64   `json:"expected_items"`
	TargetFPR     float64 `json:"target_fpr"`
}

func (s *Server) computeCapacityPlan(w http.ResponseWriter, r *http.Request) {
	var req computeCapacityPlanRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	bits, hashes, err := s.svc.ComputePlan(req.ExpectedItems, req.TargetFPR)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, map[string]interface{}{"recommended_bits": bits, "recommended_hashes": hashes})
}
