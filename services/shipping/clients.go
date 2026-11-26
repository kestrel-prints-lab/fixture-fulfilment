// Generated from testenv/topology/topology.yaml by testenv/topology/generate.js. Do not edit by hand.
package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"os"
	"time"
)

// Clients makes the outbound HTTP calls of shipping.
type Clients struct {
	http        *http.Client
	carriersURL string
}

// NewClients reads the target base URLs from the environment.
func NewClients() *Clients {
	return &Clients{
		http:        &http.Client{Timeout: 5 * time.Second},
		carriersURL: os.Getenv("CARRIERS_URL"),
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

// RateCarriers calls POST $CARRIERS_URL/v1/rates.
func (c *Clients) RateCarriers(payload map[string]any) map[string]any {
	buf, _ := json.Marshal(payload)
	resp, err := c.http.Post(c.carriersURL+"/v1/rates", "application/json", bytes.NewReader(buf))
	return decode(resp, err)
}
