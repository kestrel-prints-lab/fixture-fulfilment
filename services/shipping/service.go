// Generated from testenv/topology/topology.yaml by testenv/topology/generate.js. Do not edit by hand.
package main

import "github.com/kestrel-prints-lab/fixture-fulfilment/pkg/shipkit"

// Service holds the business logic of shipping.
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

// Quote is the business logic behind POST /v1/shipments/quote.
func (s *Service) Quote(body map[string]any) map[string]any {
	key := str(body, "id", "shipment-001")
	record := map[string]any{"id": key}
	record["ref"] = shipkit.ValidateRef(key)
	record["rateCarriers"] = s.clients.RateCarriers(body)
	return record
}

// GetShipment is the business logic behind GET /v1/shipments/{shipment_id}.
func (s *Service) GetShipment(shipmentID string) map[string]any {
	record := s.store.GetShipment(shipmentID)
	return record
}

// BookShipment is the business logic behind POST /v1/shipments/book.
func (s *Service) BookShipment(body map[string]any) map[string]any {
	key := str(body, "id", "shipment-001")
	record := map[string]any{"id": key}
	record["rateCarriers"] = s.clients.RateCarriers(body)
	s.store.SaveShipment(key, record)
	return record
}

// ListByCarrier is the business logic behind GET /v1/shipments/by-carrier/{carrier}.
func (s *Service) ListByCarrier(carrier string) map[string]any {
	record := map[string]any{"id": carrier}
	record["items"] = s.store.ListShipmentRecords()
	return record
}
