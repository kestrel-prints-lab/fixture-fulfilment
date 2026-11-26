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

// Clients makes the outbound HTTP calls of returns.
type Clients struct {
	http        *http.Client
	trackingURL string
	ledgerURL   string
}

// NewClients reads the target base URLs from the environment.
func NewClients() *Clients {
	return &Clients{
		http:        &http.Client{Timeout: 5 * time.Second},
		trackingURL: os.Getenv("TRACKING_URL"),
		ledgerURL:   os.Getenv("LEDGER_URL"),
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

// TrackShipment calls GET $TRACKING_URL/v1/tracking/{shipment_id}.
func (c *Clients) TrackShipment(shipmentID string) map[string]any {
	resp, err := c.http.Get(c.trackingURL + "/v1/tracking/" + url.PathEscape(shipmentID))
	return decode(resp, err)
}

// RefundLedger calls POST $LEDGER_URL/v1/entries.
func (c *Clients) RefundLedger(payload map[string]any) map[string]any {
	buf, _ := json.Marshal(payload)
	resp, err := c.http.Post(c.ledgerURL+"/v1/entries", "application/json", bytes.NewReader(buf))
	return decode(resp, err)
}
