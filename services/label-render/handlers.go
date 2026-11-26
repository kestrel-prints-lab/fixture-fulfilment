// Generated from testenv/topology/topology.yaml by testenv/topology/generate.js. Do not edit by hand.
package main

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
)

// Handler serves the HTTP routes.
type Handler struct {
	svc *Service
}

func (h *Handler) routes() chi.Router {
	r := chi.NewRouter()
	r.Post("/labels", h.renderLabel)
	r.Get("/labels/{label_id}", h.getLabel)
	r.Get("/templates", h.listTemplates)
	return r
}

func readJSON(r *http.Request) map[string]any {
	out := map[string]any{}
	_ = json.NewDecoder(r.Body).Decode(&out)
	return out
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}

func (h *Handler) healthz(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, map[string]any{"status": "ok"})
}

func (h *Handler) renderLabel(w http.ResponseWriter, r *http.Request) {
	body := readJSON(r)
	result := h.svc.RenderLabel(body)
	writeJSON(w, result)
}

func (h *Handler) getLabel(w http.ResponseWriter, r *http.Request) {
	labelID := chi.URLParam(r, "label_id")
	result := h.svc.GetLabel(labelID)
	writeJSON(w, result)
}

func (h *Handler) listTemplates(w http.ResponseWriter, r *http.Request) {
	result := h.svc.ListTemplates()
	writeJSON(w, result)
}
