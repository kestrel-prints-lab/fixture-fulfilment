// Generated from testenv/topology/topology.yaml by testenv/topology/generate.js. Do not edit by hand.
package main

// Service holds the business logic of carriers.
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

// Rates is the business logic behind POST /v1/rates.
func (s *Service) Rates(body map[string]any) map[string]any {
	key := str(body, "id", "rate-001")
	record := map[string]any{"id": key}
	record["carrierAPI"] = s.clients.CarrierAPI(body)
	record["boxFor"] = s.clients.BoxFor(str(body, "sku", "sku-001"))
	return record
}

// ListCarriers is the business logic behind GET /v1/carriers.
func (s *Service) ListCarriers() map[string]any {
	key := "all"
	record := map[string]any{"id": key}
	record["items"] = s.store.ListRateRecords()
	return record
}

// GetCarrier is the business logic behind GET /v1/carriers/{carrier_id}.
func (s *Service) GetCarrier(carrierID string) map[string]any {
	record := s.store.GetRate(carrierID)
	return record
}
