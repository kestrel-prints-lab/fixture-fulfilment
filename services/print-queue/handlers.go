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
	r.Post("/jobs", h.createJob)
	r.Get("/jobs/{job_id}", h.getJob)
	r.Get("/jobs", h.listJobs)
	r.Post("/jobs/{job_id}/cancel", h.cancelJob)
	r.Post("/devices/{device_id}/events", h.ingestDeviceEvent)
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

func (h *Handler) createJob(w http.ResponseWriter, r *http.Request) {
	body := readJSON(r)
	result := h.svc.CreateJob(body)
	writeJSON(w, result)
}

func (h *Handler) getJob(w http.ResponseWriter, r *http.Request) {
	jobID := chi.URLParam(r, "job_id")
	result := h.svc.GetJob(jobID)
	writeJSON(w, result)
}

func (h *Handler) listJobs(w http.ResponseWriter, r *http.Request) {
	result := h.svc.ListJobs()
	writeJSON(w, result)
}

func (h *Handler) cancelJob(w http.ResponseWriter, r *http.Request) {
	jobID := chi.URLParam(r, "job_id")
	body := readJSON(r)
	result := h.svc.CancelJob(jobID, body)
	writeJSON(w, result)
}

func (h *Handler) ingestDeviceEvent(w http.ResponseWriter, r *http.Request) {
	deviceID := chi.URLParam(r, "device_id")
	body := readJSON(r)
	result := h.svc.IngestDeviceEvent(deviceID, body)
	writeJSON(w, result)
}
