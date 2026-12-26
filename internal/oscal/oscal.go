package oscal

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"damnaudit/internal/ingest"
	"damnaudit/internal/mapping"
)

type Package struct {
	AssessmentResults AssessmentResults `json:"assessment-results"`
}

type AssessmentResults struct {
	UUID     string   `json:"uuid"`
	Metadata Metadata `json:"metadata"`
	Results  []Result `json:"results"`
}

type Metadata struct {
	Title      string     `json:"title"`
	Version    string     `json:"version"`
	OSCAL      string     `json:"oscal-version"`
	LastMod    string     `json:"last-modified"`
	Properties []Property `json:"props,omitempty"`
}

type Property struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

type Result struct {
	UUID         string        `json:"uuid"`
	Title        string        `json:"title"`
	Start        string        `json:"start"`
	Findings     []Finding     `json:"findings"`
	Observations []Observation `json:"observations"`
}

type Finding struct {
	UUID      string `json:"uuid"`
	ControlID string `json:"control-id"`
	State     string `json:"state"`
	Remarks   string `json:"remarks"`
}

type Observation struct {
	UUID      string `json:"uuid"`
	Title     string `json:"title"`
	Collected string `json:"collected"`
	Remarks   string `json:"remarks"`
}

func Build(catalog ingest.Catalog, mapped mapping.Result) Package {
	now := stableTimestamp(catalog)
	findings := make([]Finding, 0, len(mapped.Controls)+len(mapped.MissingControls)+len(mapped.Unmapped))
	for index, control := range mapped.Controls {
		findings = append(findings, Finding{UUID: fmt.Sprintf("finding-%03d-%s", index+1, control), ControlID: control, State: "satisfied", Remarks: "Mapped evidence is present; reviewer judgment remains required."})
	}
	for index, control := range mapped.MissingControls {
		findings = append(findings, Finding{UUID: fmt.Sprintf("finding-missing-%03d-%s", index+1, control), ControlID: control, State: "not-satisfied", Remarks: "No configured evidence mapping covered this baseline control; collect and review evidence."})
	}
	for index, file := range mapped.Unmapped {
		findings = append(findings, Finding{UUID: fmt.Sprintf("finding-unmapped-%03d", index+1), ControlID: "unmapped", State: "not-satisfied", Remarks: "Evidence was cataloged but no built-in mapping rule matched: " + file})
	}
	observations := make([]Observation, 0, len(catalog.Files))
	for index, file := range catalog.Files {
		observations = append(observations, Observation{UUID: fmt.Sprintf("observation-%03d", index+1), Title: file.Path, Collected: file.Modified, Remarks: "sha256=" + file.SHA256})
	}
	return Package{AssessmentResults: AssessmentResults{
		UUID:     "damnaudit-assessment-results",
		Metadata: Metadata{Title: "DamnAudit Assessment Results", Version: "0.1.0", OSCAL: "1.1.2", LastMod: now, Properties: []Property{{Name: "baseline", Value: mapped.Baseline}, {Name: "source", Value: "DamnAudit local run"}}},
		Results:  []Result{{UUID: "damnaudit-run", Title: "Evidence package run", Start: now, Findings: findings, Observations: observations}},
	}}
}

func stableTimestamp(catalog ingest.Catalog) string {
	latest := ""
	for _, file := range catalog.Files {
		if file.Modified > latest {
			latest = file.Modified
		}
	}
	if latest == "" {
		return "1970-01-01T00:00:00Z"
	}
	return latest
}

func Write(path string, pkg Package) error {
	data, err := json.MarshalIndent(pkg, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, append(data, '\n'), 0o644)
}
