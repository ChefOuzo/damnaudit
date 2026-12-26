package config

import (
	"fmt"
	"os"
	"strings"
)

const maxConfigFileBytes = 1 << 20

// MappingRule is a deliberately small, reviewable subset of the YAML mapping
// file. It keeps the starter dependency-free while making mapping behavior
// easy to inspect and extend.
type MappingRule struct {
	Name     string
	Match    []string
	Controls []string
	Reason   string
}

type MappingConfig struct {
	Catalog string
	Rules   []MappingRule
}

type Baseline struct {
	Name     string
	Catalog  string
	Profile  string
	Note     string
	Controls []string
}

func LoadMapping(path string) (MappingConfig, error) {
	data, err := readConfigFile(path)
	if err != nil {
		return MappingConfig{}, err
	}
	return parseMapping(string(data))
}

func LoadBaseline(path string) (Baseline, error) {
	data, err := readConfigFile(path)
	if err != nil {
		return Baseline{}, err
	}
	return parseBaseline(string(data))
}

func readConfigFile(path string) ([]byte, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("config path is not a regular file: %s", path)
	}
	if info.Size() > maxConfigFileBytes {
		return nil, fmt.Errorf("config file exceeds %d-byte limit: %s", maxConfigFileBytes, path)
	}
	return os.ReadFile(path)
}

func DefaultMapping() MappingConfig {
	return MappingConfig{
		Catalog: "nist-sp-800-53-rev5",
		Rules: []MappingRule{
			{Name: "nessus-technical-scan", Match: []string{"nessus"}, Controls: []string{"AC-2", "AU-2", "AU-6", "SI-2"}, Reason: "Nessus scanner output is an explicit technical signal for account, audit, and flaw review."},
			{Name: "trivy-vulnerability-results", Match: []string{"trivy"}, Controls: []string{"CM-6", "RA-5", "SI-2"}, Reason: "Trivy results identify configuration and vulnerability-management evidence."},
			{Name: "sarif-security-results", Match: []string{"*.sarif", "sarif"}, Controls: []string{"CM-6", "RA-5", "SI-2"}, Reason: "SARIF results provide portable static-analysis or security-scanning evidence."},
			{Name: "access-review-tracker", Match: []string{"access-review", "access_review"}, Controls: []string{"AC-2", "AC-3", "IA-2"}, Reason: "An access review tracker records account, privilege, and authentication review evidence."},
			{Name: "logging-policy", Match: []string{"logging", "audit"}, Controls: []string{"AU-2", "AU-3", "AU-12"}, Reason: "Logging and audit policy text describes event selection, content, and generation."},
			{Name: "incident-response-notes", Match: []string{"incident", "response"}, Controls: []string{"IR-4", "IR-8"}, Reason: "Incident-response notes provide a reviewable signal for handling and planning."},
		},
	}
}

func parseMapping(text string) (MappingConfig, error) {
	result := MappingConfig{}
	var current *MappingRule
	for _, raw := range strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n") {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if strings.HasPrefix(line, "- ") {
			key, value, ok := splitKeyValue(strings.TrimSpace(strings.TrimPrefix(line, "- ")))
			if !ok {
				continue
			}
			if key == "name" {
				if current != nil && current.Name != "" {
					result.Rules = append(result.Rules, *current)
				}
				current = &MappingRule{}
			}
			if current != nil {
				assignRule(current, key, value)
			}
			continue
		}
		key, value, ok := splitKeyValue(line)
		if !ok {
			continue
		}
		if key == "name" && current != nil && current.Name != "" {
			result.Rules = append(result.Rules, *current)
			current = &MappingRule{}
		}
		if key == "rules" {
			continue
		}
		if key == "name" && current == nil {
			current = &MappingRule{}
		}
		if current != nil && (key == "name" || key == "match" || key == "controls" || key == "reason") {
			assignRule(current, key, value)
		} else if key == "catalog" {
			result.Catalog = unquote(value)
		}
	}
	if current != nil && current.Name != "" {
		result.Rules = append(result.Rules, *current)
	}
	if result.Catalog == "" {
		return MappingConfig{}, fmt.Errorf("mapping config is missing catalog")
	}
	if len(result.Rules) == 0 {
		return MappingConfig{}, fmt.Errorf("mapping config has no rules")
	}
	for index, rule := range result.Rules {
		if rule.Name == "" || len(rule.Match) == 0 || len(rule.Controls) == 0 {
			return MappingConfig{}, fmt.Errorf("mapping rule %d must include name, match, and controls", index+1)
		}
	}
	return result, nil
}

func parseBaseline(text string) (Baseline, error) {
	result := Baseline{}
	inControls := false
	for _, raw := range strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n") {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if strings.HasPrefix(line, "- ") && inControls {
			result.Controls = append(result.Controls, unquote(strings.TrimSpace(strings.TrimPrefix(line, "- "))))
			continue
		}
		key, value, ok := splitKeyValue(line)
		if !ok {
			continue
		}
		inControls = key == "controls"
		switch key {
		case "name":
			result.Name = unquote(value)
		case "catalog":
			result.Catalog = unquote(value)
		case "profile":
			result.Profile = unquote(value)
		case "note":
			result.Note = unquote(value)
		case "controls":
			result.Controls = parseList(value)
		}
	}
	if result.Name == "" || result.Catalog == "" {
		return Baseline{}, fmt.Errorf("baseline must include name and catalog")
	}
	seen := map[string]bool{}
	for _, control := range result.Controls {
		if seen[control] {
			return Baseline{}, fmt.Errorf("baseline contains duplicate control %q", control)
		}
		seen[control] = true
	}
	return result, nil
}

func assignRule(rule *MappingRule, key, value string) {
	switch key {
	case "name":
		rule.Name = unquote(value)
	case "match":
		rule.Match = parseMatch(value)
	case "controls":
		rule.Controls = parseList(value)
	case "reason":
		rule.Reason = unquote(value)
	}
}

func parseMatch(value string) []string {
	if strings.HasPrefix(strings.TrimSpace(value), "[") {
		return parseList(value)
	}
	parts := strings.Split(unquote(value), ",")
	result := make([]string, 0, len(parts))
	for _, part := range parts {
		if item := strings.TrimSpace(part); item != "" {
			result = append(result, item)
		}
	}
	return result
}

func parseList(value string) []string {
	value = strings.TrimSpace(value)
	value = strings.TrimPrefix(value, "[")
	value = strings.TrimSuffix(value, "]")
	parts := strings.Split(value, ",")
	result := make([]string, 0, len(parts))
	for _, part := range parts {
		if item := unquote(strings.TrimSpace(part)); item != "" {
			result = append(result, item)
		}
	}
	return result
}

func splitKeyValue(line string) (string, string, bool) {
	index := strings.Index(line, ":")
	if index < 1 {
		return "", "", false
	}
	return strings.TrimSpace(line[:index]), strings.TrimSpace(line[index+1:]), true
}

func unquote(value string) string {
	value = strings.TrimSpace(value)
	if len(value) >= 2 && ((value[0] == '"' && value[len(value)-1] == '"') || (value[0] == '\'' && value[len(value)-1] == '\'')) {
		return value[1 : len(value)-1]
	}
	return value
}
