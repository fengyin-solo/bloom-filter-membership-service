package handler

import (
	"net/http"

	"bloomfilter/internal/model"
	"bloomfilter/pkg/httpx"
)

func (s *Server) registerSnapshotRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/snapshots", s.createSnapshot)
	mux.HandleFunc("GET /api/snapshots", s.listSnapshots)
	mux.HandleFunc("GET /api/snapshots/{id}", s.getSnapshot)
	mux.HandleFunc("DELETE /api/snapshots/{id}", s.deleteSnapshot)
	mux.HandleFunc("POST /api/filters/{id}/snapshot", s.exportSnapshot)
}

type createSnapshotRequest struct {
	FilterID  string `json:"filter_id"`
	BitmapHex string `json:"bitmap_hex"`
	ItemCount int64  `json:"item_count"`
}

func (s *Server) createSnapshot(w http.ResponseWriter, r *http.Request) {
	var req createSnapshotRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	sn, err := s.svc.CreateSnapshot(model.Snapshot{FilterID: req.FilterID, BitmapHex: req.BitmapHex, ItemCount: req.ItemCount})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, sn)
}

func (s *Server) listSnapshots(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.SnapshotFilter{
		FilterID: r.URL.Query().Get("filter_id"),
	}
	items, total, err := s.svc.ListSnapshots(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getSnapshot(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	sn, err := s.svc.GetSnapshot(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, sn)
}

func (s *Server) deleteSnapshot(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.svc.DeleteSnapshot(id); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}

func (s *Server) exportSnapshot(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	sn, err := s.svc.ExportSnapshot(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, sn)
}
