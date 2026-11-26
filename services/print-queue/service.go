// Generated from testenv/topology/topology.yaml by testenv/topology/generate.js. Do not edit by hand.
package main

import "github.com/kestrel-prints-lab/fixture-fulfilment/pkg/shipkit"

// Service holds the business logic of print-queue.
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

// CreateJob is the business logic behind POST /v1/jobs.
func (s *Service) CreateJob(body map[string]any) map[string]any {
	key := str(body, "id", "job-001")
	record := map[string]any{"id": key}
	record["ref"] = shipkit.ValidateRef(key)
	record["reserveStock"] = s.clients.ReserveStock(body)
	record["requestLabel"] = s.clients.RequestLabel(body)
	s.store.SaveJob(key, record)
	return record
}

// GetJob is the business logic behind GET /v1/jobs/{job_id}.
func (s *Service) GetJob(jobID string) map[string]any {
	record := s.store.GetJob(jobID)
	record["labelStatus"] = s.clients.LabelStatus(str(record, "label_id", "label-001"))
	return record
}

// ListJobs is the business logic behind GET /v1/jobs.
func (s *Service) ListJobs() map[string]any {
	key := "all"
	record := map[string]any{"id": key}
	record["items"] = s.store.ListJobRecords()
	return record
}

// CancelJob is the business logic behind POST /v1/jobs/{job_id}/cancel.
func (s *Service) CancelJob(jobID string, body map[string]any) map[string]any {
	record := s.store.GetJob(jobID)
	s.store.SaveJob(jobID, record)
	return record
}

// IngestDeviceEvent is the business logic behind POST /v1/devices/{device_id}/events.
func (s *Service) IngestDeviceEvent(deviceID string, body map[string]any) map[string]any {
	record := map[string]any{"id": deviceID}
	s.store.SaveJob(deviceID, record)
	return record
}
