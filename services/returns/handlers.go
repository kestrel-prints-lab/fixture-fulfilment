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
	r.Post("/requests", h.createReturn)
	r.Get("/requests/{return_id}", h.getReturn)
	r.Post("/requests/{return_id}/approve", h.approveReturn)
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

func (h *Handler) createReturn(w http.ResponseWriter, r *http.Request) {
	body := readJSON(r)
	result := h.svc.CreateReturn(body)
	writeJSON(w, result)
}

func (h *Handler) getReturn(w http.ResponseWriter, r *http.Request) {
	returnID := chi.URLParam(r, "return_id")
	result := h.svc.GetReturn(returnID)
	writeJSON(w, result)
}

func (h *Handler) approveReturn(w http.ResponseWriter, r *http.Request) {
	returnID := chi.URLParam(r, "return_id")
	body := readJSON(r)
	result := h.svc.ApproveReturn(returnID, body)
	writeJSON(w, result)
}
