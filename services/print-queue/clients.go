// Generated from testenv/topology/topology.yaml by testenv/topology/generate.js. Do not edit by hand.
package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/url"
	"os"
	"time"
)

// Clients makes the outbound HTTP calls of print-queue.
type Clients struct {
	http         *http.Client
	warehouseURL string
	labelURL     string
}

// NewClients reads the target base URLs from the environment.
func NewClients() *Clients {
	return &Clients{
		http:         &http.Client{Timeout: 5 * time.Second},
		warehouseURL: os.Getenv("WAREHOUSE_URL"),
		labelURL:     os.Getenv("LABEL_URL"),
	}
}

func decode(resp *http.Response, err error) map[string]any {
	out := map[string]any{}
	if err != nil {
		return out
	}
	defer resp.Body.Close()
	_ = json.NewDecoder(resp.Body).Decode(&out)
	return out
}

// ReserveStock calls POST $WAREHOUSE_URL/v1/reservations.
func (c *Clients) ReserveStock(payload map[string]any) map[string]any {
	buf, _ := json.Marshal(payload)
	resp, err := c.http.Post(c.warehouseURL+"/v1/reservations", "application/json", bytes.NewReader(buf))
	return decode(resp, err)
}

// RequestLabel calls POST $LABEL_URL/v1/labels.
func (c *Clients) RequestLabel(payload map[string]any) map[string]any {
	buf, _ := json.Marshal(payload)
	resp, err := c.http.Post(c.labelURL+"/v1/labels", "application/json", bytes.NewReader(buf))
	return decode(resp, err)
}

// LabelStatus calls GET $LABEL_URL/v1/labels/{label_id}/status.
func (c *Clients) LabelStatus(labelID string) map[string]any {
	resp, err := c.http.Get(c.labelURL + "/v1/labels/" + url.PathEscape(labelID) + "/status")
	return decode(resp, err)
}
