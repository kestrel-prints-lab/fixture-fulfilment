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
	r.Post("/rates", h.rates)
	r.Get("/carriers", h.listCarriers)
	r.Get("/carriers/{carrier_id}", h.getCarrier)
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

func (h *Handler) rates(w http.ResponseWriter, r *http.Request) {
	body := readJSON(r)
	result := h.svc.Rates(body)
	writeJSON(w, result)
}

func (h *Handler) listCarriers(w http.ResponseWriter, r *http.Request) {
	result := h.svc.ListCarriers()
	writeJSON(w, result)
}

func (h *Handler) getCarrier(w http.ResponseWriter, r *http.Request) {
	carrierID := chi.URLParam(r, "carrier_id")
	result := h.svc.GetCarrier(carrierID)
	writeJSON(w, result)
}
