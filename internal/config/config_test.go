package config

import "testing"

func TestLoadMappingParsesReviewableRules(t *testing.T) {
	got, err := parseMapping(`catalog: nist-sp-800-53-rev5
rules:
  - name: scanner
    match: "nessus,scan"
    controls: [RA-5, SI-2]
    reason: "reviewable scanner signal"
`)
	if err != nil {
		t.Fatal(err)
	}
	if got.Catalog != "nist-sp-800-53-rev5" || len(got.Rules) != 1 || got.Rules[0].Reason != "reviewable scanner signal" {
		t.Fatalf("unexpected mapping: %#v", got)
	}
}

func TestLoadBaselineParsesControlList(t *testing.T) {
	got, err := parseBaseline(`name: fedramp-moderate
catalog: nist-sp-800-53-rev5
controls:
  - AC-2
  - AU-12
`)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Controls) != 2 || got.Controls[1] != "AU-12" {
		t.Fatalf("unexpected baseline: %#v", got)
	}
}

func TestLoadMappingRejectsIncompleteRule(t *testing.T) {
	if _, err := parseMapping(`catalog: nist-sp-800-53-rev5
rules:
  - name: incomplete
    match: "scan"
`); err == nil {
		t.Fatal("expected incomplete mapping rule to fail validation")
	}
}
