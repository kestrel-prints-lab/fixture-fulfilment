// Generated from testenv/topology/topology.yaml by testenv/topology/generate.js. Do not edit by hand.
package main

import "github.com/kestrel-prints-lab/fixture-fulfilment/pkg/shipkit"

// Service holds the business logic of partner-gw.
type Service struct {
	store   *Store
	clients *Clients
}

// NewService wires the store and the outbound clients.
func NewService(store *Store, clients *Clients) *Service {
	return &Service{store: store, clients: clients}
}

func str(m map[string]any, k, def string) string {
	if v, ok := m[k].(string); ok && v != "" {
		return v
	}
	return def
}

// CreateOrder is the business logic behind POST /v1/orders.
func (s *Service) CreateOrder(body map[string]any) map[string]any {
	key := str(body, "id", "partner-001")
	record := map[string]any{"id": key}
	record["ref"] = shipkit.ValidateRef(key)
	record["submitJob"] = s.clients.SubmitJob(body)
	record["submitJobEU"] = s.clients.SubmitJobEU(body)
	s.store.SavePartner(key, record)
	return record
}

// GetOrder is the business logic behind GET /v1/orders/{order_ref}.
func (s *Service) GetOrder(orderRef string) map[string]any {
	record := s.store.GetPartner(orderRef)
	record["fetchOrder"] = s.clients.FetchOrder(str(record, "order_id", "order-001"))
	record["jobStatus"] = s.clients.JobStatus(str(record, "job_id", "job-001"))
	record["jobStatusEU"] = s.clients.JobStatusEU(str(record, "job_id", "job-001"))
	return record
}

// CreateReturn is the business logic behind POST /v1/returns.
func (s *Service) CreateReturn(body map[string]any) map[string]any {
	key := str(body, "id", "partner-001")
	record := map[string]any{"id": key}
	record["openReturn"] = s.clients.OpenReturn(body)
	s.store.SavePartner(key, record)
	return record
}

// TestWebhook is the business logic behind POST /v1/orders/{order_ref}/webhook-test.
func (s *Service) TestWebhook(orderRef string, body map[string]any) map[string]any {
	record := s.store.GetPartner(orderRef)
	record["sendTestWebhook"] = s.clients.SendTestWebhook(s.store.WebhookURL(orderRef), body)
	return record
}

// ListPartners is the business logic behind GET /admin/partners.
func (s *Service) ListPartners() map[string]any {
	key := "all"
	record := map[string]any{"id": key}
	record["items"] = s.store.ListPartnerRecords()
	return record
}

// RotateKey is the business logic behind POST /admin/partners/{partner_id}/rotate-key.
func (s *Service) RotateKey(partnerID string, body map[string]any) map[string]any {
	record := s.store.GetPartner(partnerID)
	s.store.SavePartner(partnerID, record)
	return record
}
