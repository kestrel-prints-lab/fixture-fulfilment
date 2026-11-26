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
	r.Get("/stock/{sku}", h.getStock)
	r.Post("/reservations", h.reserve)
	r.Post("/reservations/{reservation_id}/release", h.release)
	r.Get("/locations", h.listLocations)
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

func (h *Handler) getStock(w http.ResponseWriter, r *http.Request) {
	sku := chi.URLParam(r, "sku")
	result := h.svc.GetStock(sku)
	writeJSON(w, result)
}

func (h *Handler) reserve(w http.ResponseWriter, r *http.Request) {
	body := readJSON(r)
	result := h.svc.Reserve(body)
	writeJSON(w, result)
}

func (h *Handler) release(w http.ResponseWriter, r *http.Request) {
	reservationID := chi.URLParam(r, "reservation_id")
	body := readJSON(r)
	result := h.svc.Release(reservationID, body)
	writeJSON(w, result)
}

func (h *Handler) listLocations(w http.ResponseWriter, r *http.Request) {
	result := h.svc.ListLocations()
	writeJSON(w, result)
}
