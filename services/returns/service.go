// Generated from testenv/topology/topology.yaml by testenv/topology/generate.js. Do not edit by hand.
package main

import "github.com/kestrel-prints-lab/fixture-fulfilment/pkg/shipkit"

// Service holds the business logic of returns.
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

// CreateReturn is the business logic behind POST /v1/returns/requests.
func (s *Service) CreateReturn(body map[string]any) map[string]any {
	key := str(body, "id", "return-001")
	record := map[string]any{"id": key}
	record["ref"] = shipkit.ValidateRef(key)
	record["trackShipment"] = s.clients.TrackShipment(str(body, "shipment_id", "shipment-001"))
	record["refundLedger"] = s.clients.RefundLedger(body)
	s.store.SaveReturn(key, record)
	return record
}

// GetReturn is the business logic behind GET /v1/returns/requests/{return_id}.
func (s *Service) GetReturn(returnID string) map[string]any {
	record := s.store.GetReturn(returnID)
	return record
}

// ApproveReturn is the business logic behind POST /v1/returns/requests/{return_id}/approve.
func (s *Service) ApproveReturn(returnID string, body map[string]any) map[string]any {
	record := s.store.GetReturn(returnID)
	record["refundLedger"] = s.clients.RefundLedger(body)
	s.store.SaveReturn(returnID, record)
	return record
}
