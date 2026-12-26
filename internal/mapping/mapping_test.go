package mapping

import (
	"testing"

	"damnaudit/internal/config"
	"damnaudit/internal/ingest"
)

func TestEvaluateRecordsReasonAndUnmappedEvidence(t *testing.T) {
	defaults := config.DefaultMapping()
	result := EvaluateWithRules(ingest.Catalog{Files: []ingest.Evidence{{Path: "nessus-scan.csv"}, {Path: "random.txt"}}}, "fedramp-moderate", defaults.Rules, []string{"AC-2", "AU-9"})
	if len(result.Links) == 0 || result.Links[0].ControlID != "AC-2" {
		t.Fatalf("expected explicit AC-2 mapping: %#v", result)
	}
	if result.Links[0].Reason == "" {
		t.Fatal("mapping reason must be reviewable")
	}
	if len(result.Unmapped) != 1 || result.Unmapped[0] != "random.txt" {
		t.Fatalf("expected unmapped file: %#v", result)
	}
	if len(result.MissingControls) != 1 || result.MissingControls[0] != "AU-9" {
		t.Fatalf("expected missing baseline control: %#v", result)
	}
}

func TestEvaluateSupportsWildcardFilePatterns(t *testing.T) {
	result := EvaluateWithRules(ingest.Catalog{Files: []ingest.Evidence{{Path: "reports/build.sarif"}}}, "custom", []config.MappingRule{{Name: "sarif", Match: []string{"*.sarif"}, Controls: []string{"RA-5"}}}, nil)
	if len(result.Links) != 1 || result.Links[0].ControlID != "RA-5" {
		t.Fatalf("expected wildcard mapping: %#v", result)
	}
}
