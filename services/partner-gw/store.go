// Generated from testenv/topology/topology.yaml by testenv/topology/generate.js. Do not edit by hand.
package main

import "sync"

// Store keeps partner records in memory.
type Store struct {
	mu       sync.RWMutex
	records  map[string]map[string]any
	webhooks map[string]string // the partner_webhooks table
}

// NewStore returns an empty store.
func NewStore() *Store {
	return &Store{records: map[string]map[string]any{}, webhooks: map[string]string{}}
}

func (s *Store) GetPartner(key string) map[string]any {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if r, ok := s.records[key]; ok {
		return r
	}
	return map[string]any{"id": key}
}

func (s *Store) SavePartner(key string, record map[string]any) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.records[key] = record
}

func (s *Store) ListPartnerRecords() []map[string]any {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]map[string]any, 0, len(s.records))
	for _, r := range s.records {
		out = append(out, r)
	}
	return out
}

func (s *Store) DeletePartner(key string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.records, key)
}

func (s *Store) WebhookURL(key string) string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.webhooks[key]
}
