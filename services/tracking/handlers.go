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
	r.Get("/{shipment_id}", h.track)
	r.Post("/{shipment_id}/events", h.addEvent)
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

func (h *Handler) track(w http.ResponseWriter, r *http.Request) {
	shipmentID := chi.URLParam(r, "shipment_id")
	result := h.svc.Track(shipmentID)
	writeJSON(w, result)
}

func (h *Handler) addEvent(w http.ResponseWriter, r *http.Request) {
	shipmentID := chi.URLParam(r, "shipment_id")
	body := readJSON(r)
	result := h.svc.AddEvent(shipmentID, body)
	writeJSON(w, result)
}
