// Generated from testenv/topology/topology.yaml by testenv/topology/generate.js. Do not edit by hand.
package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"os"
	"time"
)

// Clients makes the outbound HTTP calls of label-render.
type Clients struct {
	http        *http.Client
	shippingURL string
	mediaURL    string
}

// NewClients reads the target base URLs from the environment.
func NewClients() *Clients {
	return &Clients{
		http:        &http.Client{Timeout: 5 * time.Second},
		shippingURL: os.Getenv("SHIPPING_URL"),
		mediaURL:    os.Getenv("MEDIA_URL"),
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

// QuoteShipment calls POST $SHIPPING_URL/v1/shipments/quote.
func (c *Clients) QuoteShipment(payload map[string]any) map[string]any {
	buf, _ := json.Marshal(payload)
	resp, err := c.http.Post(c.shippingURL+"/v1/shipments/quote", "application/json", bytes.NewReader(buf))
	return decode(resp, err)
}

// StoreAsset calls POST $MEDIA_URL/v1/assets/upload.
func (c *Clients) StoreAsset(payload map[string]any) map[string]any {
	buf, _ := json.Marshal(payload)
	resp, err := c.http.Post(c.mediaURL+"/v1/assets/upload", "application/json", bytes.NewReader(buf))
	return decode(resp, err)
}
