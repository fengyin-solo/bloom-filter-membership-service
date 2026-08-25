package handler

import (
	"net/http"

	"bloomfilter/internal/model"
	"bloomfilter/pkg/httpx"
)

func (s *Server) registerHashStrategyRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/hash-strategies", s.createHashStrategy)
	mux.HandleFunc("GET /api/hash-strategies", s.listHashStrategies)
	mux.HandleFunc("GET /api/hash-strategies/{id}", s.getHashStrategy)
	mux.HandleFunc("PUT /api/hash-strategies/{id}", s.updateHashStrategy)
	mux.HandleFunc("DELETE /api/hash-strategies/{id}", s.deleteHashStrategy)
}

type createHashStrategyRequest struct {
	Name      string `json:"name"`
	Algorithm string `json:"algorithm"`
	Seed      int64  `json:"seed"`
}

func (s *Server) createHashStrategy(w http.ResponseWriter, r *http.Request) {
	var req createHashStrategyRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	h, err := s.svc.CreateHashStrategy(model.HashStrategy{Name: req.Name, Algorithm: req.Algorithm, Seed: req.Seed})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, h)
}

func (s *Server) listHashStrategies(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.HashStrategyFilter{
		Algorithm: r.URL.Query().Get("algorithm"),
		Keyword:   r.URL.Query().Get("keyword"),
	}
	items, total, err := s.svc.ListHashStrategies(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getHashStrategy(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	h, err := s.svc.GetHashStrategy(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, h)
}

type updateHashStrategyRequest struct {
	Name      string `json:"name"`
	Algorithm string `json:"algorithm"`
	Seed      int64  `json:"seed"`
}

func (s *Server) updateHashStrategy(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req updateHashStrategyRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	h, err := s.svc.UpdateHashStrategy(id, model.HashStrategy{Name: req.Name, Algorithm: req.Algorithm, Seed: req.Seed})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, h)
}

func (s *Server) deleteHashStrategy(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.svc.DeleteHashStrategy(id); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}
