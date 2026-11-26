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

func (h *Handler) register(r chi.Router) {
	r.Post("/v1/orders", h.createOrder)
	r.Get("/v1/orders/{order_ref}", h.getOrder)
	r.Post("/v1/returns", h.createReturn)
	r.Post("/v1/orders/{order_ref}/webhook-test", h.testWebhook)
	r.Get("/admin/partners", h.listPartners)
	r.Post("/admin/partners/{partner_id}/rotate-key", h.rotateKey)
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

func (h *Handler) createOrder(w http.ResponseWriter, r *http.Request) {
	body := readJSON(r)
	result := h.svc.CreateOrder(body)
	writeJSON(w, result)
}

func (h *Handler) getOrder(w http.ResponseWriter, r *http.Request) {
	orderRef := chi.URLParam(r, "order_ref")
	result := h.svc.GetOrder(orderRef)
	writeJSON(w, result)
}

func (h *Handler) createReturn(w http.ResponseWriter, r *http.Request) {
	body := readJSON(r)
	result := h.svc.CreateReturn(body)
	writeJSON(w, result)
}

func (h *Handler) testWebhook(w http.ResponseWriter, r *http.Request) {
	orderRef := chi.URLParam(r, "order_ref")
	body := readJSON(r)
	result := h.svc.TestWebhook(orderRef, body)
	writeJSON(w, result)
}

func (h *Handler) listPartners(w http.ResponseWriter, r *http.Request) {
	result := h.svc.ListPartners()
	writeJSON(w, result)
}

func (h *Handler) rotateKey(w http.ResponseWriter, r *http.Request) {
	partnerID := chi.URLParam(r, "partner_id")
	body := readJSON(r)
	result := h.svc.RotateKey(partnerID, body)
	writeJSON(w, result)
}
