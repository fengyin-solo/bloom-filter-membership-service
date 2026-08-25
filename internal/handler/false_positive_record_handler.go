package handler

import (
	"net/http"

	"bloomfilter/internal/model"
	"bloomfilter/pkg/httpx"
)

func (s *Server) registerFalsePositiveRecordRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/false-positives", s.createFalsePositiveRecord)
	mux.HandleFunc("GET /api/false-positives", s.listFalsePositiveRecords)
	mux.HandleFunc("GET /api/false-positives/{id}", s.getFalsePositiveRecord)
	mux.HandleFunc("DELETE /api/false-positives/{id}", s.deleteFalsePositiveRecord)
	mux.HandleFunc("POST /api/false-positives/batch-delete", s.batchDeleteFalsePositiveRecords)
}

type createFalsePositiveRecordRequest struct {
	FilterID   string `json:"filter_id"`
	Key        string `json:"key"`
	StrategyID string `json:"strategy_id"`
	Reason     string `json:"reason"`
}

func (s *Server) createFalsePositiveRecord(w http.ResponseWriter, r *http.Request) {
	var req createFalsePositiveRecordRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	f, err := s.svc.CreateFalsePositiveRecord(model.FalsePositiveRecord{FilterID: req.FilterID, Key: req.Key, StrategyID: req.StrategyID, Reason: req.Reason})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, f)
}

func (s *Server) listFalsePositiveRecords(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.FalsePositiveRecordFilter{
		FilterID: r.URL.Query().Get("filter_id"),
		Keyword:  r.URL.Query().Get("keyword"),
	}
	items, total, err := s.svc.ListFalsePositiveRecords(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getFalsePositiveRecord(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	f, err := s.svc.GetFalsePositiveRecord(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, f)
}

func (s *Server) deleteFalsePositiveRecord(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.svc.DeleteFalsePositiveRecord(id); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}

func (s *Server) batchDeleteFalsePositiveRecords(w http.ResponseWriter, r *http.Request) {
	var req batchDeleteRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	n, err := s.svc.BatchDeleteFalsePositiveRecords(req.IDs)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, map[string]interface{}{"deleted": n})
}
