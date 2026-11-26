// Generated from testenv/topology/topology.yaml by testenv/topology/generate.js. Do not edit by hand.
package main

import (
	"encoding/json"
	"net/http"
	"net/url"
	"os"
	"time"
)

// Clients makes the outbound HTTP calls of tracking.
type Clients struct {
	http        *http.Client
	shippingURL string
}

// NewClients reads the target base URLs from the environment.
func NewClients() *Clients {
	return &Clients{
		http:        &http.Client{Timeout: 5 * time.Second},
		shippingURL: os.Getenv("SHIPPING_URL"),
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

// ShipmentDetails calls GET $SHIPPING_URL/v1/shipments/{shipment_id}.
func (c *Clients) ShipmentDetails(shipmentID string) map[string]any {
	resp, err := c.http.Get(c.shippingURL + "/v1/shipments/" + url.PathEscape(shipmentID))
	return decode(resp, err)
}
