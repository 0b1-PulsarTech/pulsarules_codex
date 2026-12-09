package findings

import (
	"encoding/json"
	"slices"
	"testing"
)

type looseObject = map[string]any

func TestReport_SARIF_ConformsToTheSchemaShape(t *testing.T) {
	t.Parallel()

	got, err := sarifFixture().SARIF("1.2.3")
	if err != nil {
		t.Fatalf("SARIF: %v", err)
	}
	var doc looseObject
	if err = json.Unmarshal(got, &doc); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if doc["version"] != "2.1.0" {
		t.Errorf("version = %v, want 2.1.0", doc["version"])
	}
	runs := asList(t, doc["runs"])
	if len(runs) == 0 || len(runs) > 20 {
		t.Fatalf("runs = %d, want 1..20", len(runs))
	}
	for _, rawRun := range runs {
		checkRun(t, asObject(t, rawRun))
	}
}

func asObject(t *testing.T, value any) looseObject {
	t.Helper()
	object, ok := value.(looseObject)
	if !ok {
		t.Fatalf("%v is not a JSON object", value)
	}
	return object
}

func asList(t *testing.T, value any) []any {
	t.Helper()
	list, ok := value.([]any)
	if !ok {
		t.Fatalf("%v is not a JSON array", value)
	}
	return list
}

func checkRun(t *testing.T, run looseObject) {
	t.Helper()
	driver := asObject(t, asObject(t, run["tool"])["driver"])
	if name, _ := driver["name"].(string); name == "" {
		t.Errorf("driver without a name: %v", driver)
	}
	rules := asList(t, driver["rules"])
	known := make([]string, 0, len(rules))
	for _, rule := range rules {
		id, _ := asObject(t, rule)["id"].(string)
		known = append(known, id)
	}
	if id, _ := asObject(t, run["automationDetails"])["id"].(string); id == "" {
		t.Errorf("run %v has no automationDetails.id", driver["name"])
	}
	for _, rawResult := range asList(t, run["results"]) {
		result := asObject(t, rawResult)
		ruleID, _ := result["ruleId"].(string)
		if !slices.Contains(known, ruleID) {
			t.Errorf("ruleId %q is not declared in the driver rules %v", ruleID, known)
		}
		level, _ := result["level"].(string)
		if !slices.Contains([]string{"error", "warning", "note", "none"}, level) {
			t.Errorf("level %v is outside the SARIF enum", result["level"])
		}
		if text, _ := asObject(t, result["message"])["text"].(string); text == "" {
			t.Errorf("result %q has no message.text", ruleID)
		}
		checkLocations(t, result)
		for key, value := range asObject(t, result["partialFingerprints"]) {
			if text, _ := value.(string); text == "" {
				t.Errorf("fingerprint %q is not a non-empty string", key)
			}
		}
	}
}

func checkLocations(t *testing.T, result looseObject) {
	t.Helper()
	locations, _ := result["locations"].([]any)
	for _, location := range locations {
		physical := asObject(t, asObject(t, location)["physicalLocation"])
		if uri, _ := asObject(t, physical["artifactLocation"])["uri"].(string); uri == "" {
			t.Errorf("location without a uri: %v", physical)
		}
		region, hasRegion := physical["region"].(looseObject)
		if line, _ := region["startLine"].(float64); hasRegion && line < 1 {
			t.Errorf("startLine %v is below 1", region["startLine"])
		}
	}
}
