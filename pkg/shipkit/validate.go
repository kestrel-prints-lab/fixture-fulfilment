// Package shipkit holds helpers shared by the fulfilment services.
// Generated from testenv/topology/topology.yaml by testenv/topology/generate.js. Do not edit by hand.
package shipkit

import "strings"

// ValidateRef trims a reference and replaces an empty one.
func ValidateRef(ref string) string {
	ref = strings.TrimSpace(ref)
	if ref == "" {
		return "unknown"
	}
	return ref
}
