package api

import (
	"net/http"

	"github.com/quanttide/qtdata-provider/internal/model"
	"github.com/quanttide/qtdata-provider/internal/store"
)

// RegisterProjectRoutes 挂载项目 CRUD：/projects。
// 接续 Python 版 Project 能力（createdAt / updatedAt 由服务端维护）。
func RegisterProjectRoutes(mux *http.ServeMux, st store.Store) {
	h := &resource[*model.Project]{
		store:      st,
		collection: "qtdata/projects",
		newItem:    func() *model.Project { return new(model.Project) },
		validate: func(p *model.Project) string {
			if p.Name == "" {
				return "name is required"
			}
			return ""
		},
		onCreate: func(p *model.Project) {
			now := nowRFC3339()
			p.CreatedAt = now
			p.UpdatedAt = now
		},
		onUpdate: func(p *model.Project) {
			p.UpdatedAt = nowRFC3339()
		},
	}
	mux.HandleFunc("GET /projects", h.list)
	mux.HandleFunc("POST /projects", h.create)
	mux.HandleFunc("GET /projects/{id}", h.get)
	mux.HandleFunc("GET /projects/{id}/summary", func(w http.ResponseWriter, r *http.Request) {
		projectSummary(w, r, st)
	})
	mux.HandleFunc("PUT /projects/{id}", h.update)
	mux.HandleFunc("DELETE /projects/{id}", h.delete)
}
