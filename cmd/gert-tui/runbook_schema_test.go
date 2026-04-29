package main

import (
	"io/fs"
	"testing"

	"gopkg.in/yaml.v3"
)

// runbookDoc is a helper to parse a runbook YAML into a map
func runbookDoc(t *testing.T, filename string) map[string]interface{} {
	t.Helper()
	data, err := fs.ReadFile(runbookFS, "runbooks/"+filename)
	if err != nil {
		t.Fatalf("failed to read %s: %v (pending Roy's runbooks)", filename, err)
	}

	var doc map[string]interface{}
	if err := yaml.Unmarshal(data, &doc); err != nil {
		t.Fatalf("failed to parse %s as YAML: %v", filename, err)
	}

	return doc
}

// hasStep checks if a flow contains a step with a specific type
func hasStep(flow []interface{}, stepType string) bool {
	for _, item := range flow {
		stepNode, ok := item.(map[string]interface{})
		if !ok {
			continue
		}

		step, ok := stepNode["step"].(map[string]interface{})
		if !ok {
			continue
		}

		if typ, ok := step["type"].(string); ok && typ == stepType {
			return true
		}
	}
	return false
}

// hasIncludeReference checks if any branch step includes a specific runbook
func hasIncludeReference(flow []interface{}, runbookName string) bool {
	for _, item := range flow {
		stepNode, ok := item.(map[string]interface{})
		if !ok {
			continue
		}

		step, ok := stepNode["step"].(map[string]interface{})
		if !ok {
			continue
		}

		// Check for include step
		if includeBlock, ok := step["include"].(map[string]interface{}); ok {
			if rb, ok := includeBlock["runbook"].(string); ok && rb == runbookName {
				return true
			}
		}

		// Check for branch step with nested steps
		if branchBlock, ok := step["branches"].([]interface{}); ok {
			for _, branchItem := range branchBlock {
				branch, ok := branchItem.(map[string]interface{})
				if !ok {
					continue
				}

				if steps, ok := branch["steps"].([]interface{}); ok {
					if hasIncludeReference(steps, runbookName) {
						return true
					}
				}
			}
		}

		// Check for decision routes that reference runbooks
		if routes, ok := step["routes"].([]interface{}); ok {
			for _, routeItem := range routes {
				route, ok := routeItem.(map[string]interface{})
				if !ok {
					continue
				}

				if rb, ok := route["runbook"].(string); ok && rb == runbookName {
					return true
				}
			}
		}
	}
	return false
}

// TestNetDiagHasRequiredFields checks: name, version, description, steps present
func TestNetDiagHasRequiredFields(t *testing.T) {
	if !IsImplemented() {
		t.Skip("runbookFS not properly embedded")
	}

	doc := runbookDoc(t, "net-diag.yaml")

	// Check required top-level fields
	if _, ok := doc["name"]; !ok {
		t.Error("net-diag.yaml missing 'name' field")
	}

	if _, ok := doc["apiVersion"]; !ok {
		t.Error("net-diag.yaml missing 'apiVersion' field")
	}

	if _, ok := doc["description"]; !ok {
		t.Error("net-diag.yaml missing 'description' field")
	}

	flow, ok := doc["flow"].([]interface{})
	if !ok || len(flow) == 0 {
		t.Error("net-diag.yaml missing or empty 'flow' array")
	}
}

// TestNetDiagHasChoiceStep verifies at least one choice step exists
func TestNetDiagHasChoiceStep(t *testing.T) {
	if !IsImplemented() {
		t.Skip("runbookFS not properly embedded")
	}

	doc := runbookDoc(t, "net-diag.yaml")
	flow, ok := doc["flow"].([]interface{})
	if !ok {
		t.Fatal("net-diag.yaml has no flow array")
	}

	if !hasStep(flow, "choice") {
		t.Error("net-diag.yaml has no choice step")
	}
}

// TestNetDiagHasBranchStep verifies at least one branch step exists
func TestNetDiagHasBranchStep(t *testing.T) {
	if !IsImplemented() {
		t.Skip("runbookFS not properly embedded")
	}

	doc := runbookDoc(t, "net-diag.yaml")
	flow, ok := doc["flow"].([]interface{})
	if !ok {
		t.Fatal("net-diag.yaml has no flow array")
	}

	if !hasStep(flow, "branch") {
		t.Error("net-diag.yaml has no branch step")
	}
}

// TestNetDiagHasCollectorStep verifies at least one collector step exists
func TestNetDiagHasCollectorStep(t *testing.T) {
	if !IsImplemented() {
		t.Skip("runbookFS not properly embedded")
	}

	doc := runbookDoc(t, "net-diag.yaml")
	flow, ok := doc["flow"].([]interface{})
	if !ok {
		t.Fatal("net-diag.yaml has no flow array")
	}

	if !hasStep(flow, "collector") {
		t.Error("net-diag.yaml has no collector step")
	}
}

// TestSSLCheckIsIncludedByNetDiag verifies net-diag references ssl-check
func TestSSLCheckIsIncludedByNetDiag(t *testing.T) {
	if !IsImplemented() {
		t.Skip("runbookFS not properly embedded")
	}

	doc := runbookDoc(t, "net-diag.yaml")
	flow, ok := doc["flow"].([]interface{})
	if !ok {
		t.Fatal("net-diag.yaml has no flow array")
	}

	if !hasIncludeReference(flow, "ssl-check.yaml") {
		t.Error("net-diag.yaml does not include ssl-check.yaml")
	}
}

// TestSSLCheckHasRequiredFields checks ssl-check.yaml structure
func TestSSLCheckHasRequiredFields(t *testing.T) {
	if !IsImplemented() {
		t.Skip("runbookFS not properly embedded")
	}

	doc := runbookDoc(t, "ssl-check.yaml")

	if _, ok := doc["name"]; !ok {
		t.Error("ssl-check.yaml missing 'name' field")
	}

	if _, ok := doc["apiVersion"]; !ok {
		t.Error("ssl-check.yaml missing 'apiVersion' field")
	}

	if _, ok := doc["description"]; !ok {
		t.Error("ssl-check.yaml missing 'description' field")
	}

	flow, ok := doc["flow"].([]interface{})
	if !ok || len(flow) == 0 {
		t.Error("ssl-check.yaml missing or empty 'flow' array")
	}
}
