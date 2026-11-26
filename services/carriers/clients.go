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

const (
	carrierAPIBase = "https://api.example.com"
)

// Clients makes the outbound HTTP calls of carriers.
type Clients struct {
	http         *http.Client
	packagingURL string
}

// NewClients reads the target base URLs from the environment.
func NewClients() *Clients {
	return &Clients{
		http:         &http.Client{Timeout: 5 * time.Second},
		packagingURL: os.Getenv("PACKAGING_URL"),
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

// CarrierAPI calls POST https://api.example.com/v1/carrier-rates.
func (c *Clients) CarrierAPI(payload map[string]any) map[string]any {
	buf, _ := json.Marshal(payload)
	resp, err := c.http.Post(carrierAPIBase+"/v1/carrier-rates", "application/json", bytes.NewReader(buf))
	return decode(resp, err)
}

// BoxFor calls GET $PACKAGING_URL/v1/boxes/{sku}.
func (c *Clients) BoxFor(sku string) map[string]any {
	resp, err := c.http.Get(c.packagingURL + "/v1/boxes/" + url.PathEscape(sku))
	return decode(resp, err)
}
