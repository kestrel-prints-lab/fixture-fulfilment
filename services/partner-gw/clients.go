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

// Clients makes the outbound HTTP calls of partner-gw.
type Clients struct {
	http            *http.Client
	printQueueURL   string
	euPrintQueueURL string
	ordersURL       string
	returnsURL      string
}

// NewClients reads the target base URLs from the environment.
func NewClients() *Clients {
	return &Clients{
		http:            &http.Client{Timeout: 5 * time.Second},
		printQueueURL:   os.Getenv("PRINT_QUEUE_URL"),
		euPrintQueueURL: os.Getenv("EU_PRINT_QUEUE_URL"),
		ordersURL:       os.Getenv("ORDERS_URL"),
		returnsURL:      os.Getenv("RETURNS_URL"),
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

// SubmitJob calls POST $PRINT_QUEUE_URL/v1/jobs.
func (c *Clients) SubmitJob(payload map[string]any) map[string]any {
	buf, _ := json.Marshal(payload)
	resp, err := c.http.Post(c.printQueueURL+"/v1/jobs", "application/json", bytes.NewReader(buf))
	return decode(resp, err)
}

// SubmitJobEU calls POST $EU_PRINT_QUEUE_URL/v1/jobs.
func (c *Clients) SubmitJobEU(payload map[string]any) map[string]any {
	buf, _ := json.Marshal(payload)
	resp, err := c.http.Post(c.euPrintQueueURL+"/v1/jobs", "application/json", bytes.NewReader(buf))
	return decode(resp, err)
}

// FetchOrder calls GET $ORDERS_URL/api/orders/{order_id}.
func (c *Clients) FetchOrder(orderID string) map[string]any {
	resp, err := c.http.Get(c.ordersURL + "/api/orders/" + url.PathEscape(orderID))
	return decode(resp, err)
}

// JobStatus calls GET $PRINT_QUEUE_URL/v1/jobs/{job_id}.
func (c *Clients) JobStatus(jobID string) map[string]any {
	resp, err := c.http.Get(c.printQueueURL + "/v1/jobs/" + url.PathEscape(jobID))
	return decode(resp, err)
}

// JobStatusEU calls GET $EU_PRINT_QUEUE_URL/v1/jobs/{job_id}.
func (c *Clients) JobStatusEU(jobID string) map[string]any {
	resp, err := c.http.Get(c.euPrintQueueURL + "/v1/jobs/" + url.PathEscape(jobID))
	return decode(resp, err)
}

// OpenReturn calls POST $RETURNS_URL/v1/returns/requests.
func (c *Clients) OpenReturn(payload map[string]any) map[string]any {
	buf, _ := json.Marshal(payload)
	resp, err := c.http.Post(c.returnsURL+"/v1/returns/requests", "application/json", bytes.NewReader(buf))
	return decode(resp, err)
}

// SendTestWebhook calls POST <partner_webhooks>.
func (c *Clients) SendTestWebhook(target string, payload map[string]any) map[string]any {
	buf, _ := json.Marshal(payload)
	resp, err := c.http.Post(target, "application/json", bytes.NewReader(buf))
	return decode(resp, err)
}
