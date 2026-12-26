package mapping

import (
	"encoding/json"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"

	"damnaudit/internal/config"
	"damnaudit/internal/ingest"
)

type Link struct {
	EvidencePath string `json:"evidence_path"`
	ControlID    string `json:"control_id"`
	Rule         string `json:"rule"`
	Reason       string `json:"reason"`
}

type Result struct {
	Version         string   `json:"version"`
	Baseline        string   `json:"baseline"`
	Links           []Link   `json:"links"`
	Unmapped        []string `json:"unmapped"`
	Controls        []string `json:"controls"`
	MissingControls []string `json:"missing_controls,omitempty"`
}

func Evaluate(catalog ingest.Catalog, baseline string) Result {
	defaults := config.DefaultMapping()
	return EvaluateWithRules(catalog, baseline, defaults.Rules, nil)
}

func EvaluateWithRules(catalog ingest.Catalog, baseline string, rules []config.MappingRule, baselineControls []string) Result {
	result := Result{Version: "0.1", Baseline: baseline, Links: []Link{}, Unmapped: []string{}, Controls: []string{}, MissingControls: []string{}}
	controlSet := map[string]bool{}
	for _, file := range catalog.Files {
		name := strings.ToLower(filepath.ToSlash(file.Path))
		matched := false
		for _, candidate := range rules {
			if !containsAny(name, candidate.Match) {
				continue
			}
			matched = true
			reason := candidate.Reason
			if reason == "" {
				reason = "Configured mapping rule matched this evidence path."
			}
			for _, control := range candidate.Controls {
				result.Links = append(result.Links, Link{EvidencePath: file.Path, ControlID: control, Rule: candidate.Name, Reason: reason})
				controlSet[control] = true
			}
			break
		}
		if !matched {
			result.Unmapped = append(result.Unmapped, file.Path)
		}
	}
	for control := range controlSet {
		result.Controls = append(result.Controls, control)
	}
	for _, control := range baselineControls {
		if !controlSet[control] {
			result.MissingControls = append(result.MissingControls, control)
		}
	}
	sort.Strings(result.Unmapped)
	sort.Strings(result.Controls)
	sort.Strings(result.MissingControls)
	sort.Slice(result.Links, func(i, j int) bool {
		if result.Links[i].EvidencePath == result.Links[j].EvidencePath {
			return result.Links[i].ControlID < result.Links[j].ControlID
		}
		return result.Links[i].EvidencePath < result.Links[j].EvidencePath
	})
	return result
}

func Read(path string) (Result, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Result{}, err
	}
	var result Result
	if err := json.Unmarshal(data, &result); err != nil {
		return Result{}, err
	}
	return result, nil
}

func Write(path string, result Result) error {
	data, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, append(data, '\n'), 0o644)
}

func containsAny(value string, needles []string) bool {
	for _, needle := range needles {
		pattern := strings.ToLower(strings.TrimSpace(needle))
		if strings.Contains(pattern, "*") {
			if matched, err := path.Match(pattern, value); err == nil && matched {
				return true
			}
			if matched, err := path.Match(pattern, path.Base(value)); err == nil && matched {
				return true
			}
		} else if strings.Contains(value, pattern) {
			return true
		}
	}
	return false
}
