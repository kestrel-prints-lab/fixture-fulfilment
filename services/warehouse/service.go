// Generated from testenv/topology/topology.yaml by testenv/topology/generate.js. Do not edit by hand.
package main

import "github.com/kestrel-prints-lab/fixture-fulfilment/pkg/shipkit"

// Service holds the business logic of warehouse.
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

// GetStock is the business logic behind GET /v1/stock/{sku}.
func (s *Service) GetStock(sku string) map[string]any {
	record := s.store.GetStock(sku)
	return record
}

// Reserve is the business logic behind POST /v1/reservations.
func (s *Service) Reserve(body map[string]any) map[string]any {
	key := str(body, "id", "stock-001")
	record := map[string]any{"id": key}
	record["ref"] = shipkit.ValidateRef(key)
	s.store.SaveStock(key, record)
	return record
}

// Release is the business logic behind POST /v1/reservations/{reservation_id}/release.
func (s *Service) Release(reservationID string, body map[string]any) map[string]any {
	record := map[string]any{"id": reservationID}
	s.store.DeleteStock(reservationID)
	record["deleted"] = true
	return record
}

// ListLocations is the business logic behind GET /v1/locations.
func (s *Service) ListLocations() map[string]any {
	key := "all"
	record := map[string]any{"id": key}
	record["items"] = s.store.ListStockRecords()
	return record
}
