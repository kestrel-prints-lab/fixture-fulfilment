// Generated from testenv/topology/topology.yaml by testenv/topology/generate.js. Do not edit by hand.
package main

// Service holds the business logic of label-render.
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

// RenderLabel is the business logic behind POST /v1/labels.
func (s *Service) RenderLabel(body map[string]any) map[string]any {
	key := str(body, "id", "label-001")
	record := map[string]any{"id": key}
	record["quoteShipment"] = s.clients.QuoteShipment(body)
	record["storeAsset"] = s.clients.StoreAsset(body)
	s.store.SaveLabel(key, record)
	return record
}

// GetLabel is the business logic behind GET /v1/labels/{label_id}.
func (s *Service) GetLabel(labelID string) map[string]any {
	record := s.store.GetLabel(labelID)
	return record
}

// ListTemplates is the business logic behind GET /v1/templates.
func (s *Service) ListTemplates() map[string]any {
	key := "all"
	record := map[string]any{"id": key}
	record["items"] = s.store.ListLabelRecords()
	return record
}
