// Generated from testenv/topology/topology.yaml by testenv/topology/generate.js. Do not edit by hand.
package main

// Service holds the business logic of tracking.
type Service struct {
	store   *Store
	clients *Clients
}

// NewService wires the store and the outbound clients.
func NewService(store *Store, clients *Clients) *Service {
	return &Service{store: store, clients: clients}
}

// Track is the business logic behind GET /v1/tracking/{shipment_id}.
func (s *Service) Track(shipmentID string) map[string]any {
	record := map[string]any{"id": shipmentID}
	record["shipmentDetails"] = s.clients.ShipmentDetails(shipmentID)
	record["items"] = s.store.ListEventRecords()
	return record
}

// AddEvent is the business logic behind POST /v1/tracking/{shipment_id}/events.
func (s *Service) AddEvent(shipmentID string, body map[string]any) map[string]any {
	record := map[string]any{"id": shipmentID}
	s.store.SaveEvent(shipmentID, record)
	return record
}
