package main

import (
	"os"
	"strings"
	"testing"
)

func TestOpenAPIIncludesCriticalRoutes(t *testing.T) {
	content, err := os.ReadFile("../../docs/openapi.yaml")
	if err != nil {
		t.Fatalf("read OpenAPI spec: %v", err)
	}
	spec := string(content)

	requiredPaths := []string{
		"/auth/me:",
		"/projects:",
		"/vendors:",
		"/intake-requests:",
		"/intake-requests/{id}/convert-to-pr:",
		"/purchase-requests:",
		"/rfqs:",
		"/purchase-orders:",
		"/contracts:",
		"/clm/dashboard:",
		"/clm/contracts/{contractId}/compliance-check:",
		"/grn:",
		"/invoices:",
		"/finance/dashboard:",
		"/analytics/dashboard:",
		"/analytics/spend-cube:",
		"/platform/dashboard:",
		"/platform/identity-providers:",
		"/automation/dashboard:",
		"/automation/domain-events:",
		"/data-platform/dashboard:",
		"/data-platform/quality-findings:",
		"/integrations/dashboard:",
		"/integrations/connectors:",
		"/finance/invoices/{invoiceId}/ap-postings:",
		"/audit-logs:",
		"/files/upload:",
	}

	for _, path := range requiredPaths {
		if !strings.Contains(spec, path) {
			t.Fatalf("OpenAPI spec is missing %s", path)
		}
	}
}
