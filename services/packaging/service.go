// Generated from testenv/topology/topology.yaml by testenv/topology/generate.js. Do not edit by hand.
package main

// Service holds the business logic of packaging.
type Service struct {
	store   *Store
	clients *Clients
}

// NewService wires the store and the outbound clients.
func NewService(store *Store, clients *Clients) *Service {
	return &Service{store: store, clients: clients}
}

// GetBox is the business logic behind GET /v1/boxes/{sku}.
func (s *Service) GetBox(sku string) map[string]any {
	record := s.store.GetBox(sku)
	return record
}

// ListBoxes is the business logic behind GET /v1/boxes.
func (s *Service) ListBoxes() map[string]any {
	key := "all"
	record := map[string]any{"id": key}
	record["items"] = s.store.ListBoxRecords()
	return record
}
