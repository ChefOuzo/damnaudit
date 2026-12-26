package report

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"damnaudit/internal/diff"
	"damnaudit/internal/ingest"
	"damnaudit/internal/mapping"
)

func Write(path string, catalog ingest.Catalog, mapped mapping.Result, changes diff.Result) error {
	content := fmt.Sprintf(`# DamnAudit gap report

Baseline: %s  
Evidence files: %d  
Mapped controls: %d  
Baseline controls still missing: %d  
Unmapped evidence: %d

> This is a review queue, not a certification or compliance determination. Validate every mapping and collect the missing evidence before making a claim.

## Explicit mappings

%s

## Unmapped evidence

%s

## Baseline controls without mapped evidence

%s

## Since the previous run

- Added evidence: %d
- Removed evidence: %d
- Changed evidence: %d
- Newly covered controls: %d
- Controls no longer covered: %d
`, mapped.Baseline, len(catalog.Files), len(mapped.Controls), len(mapped.MissingControls), len(mapped.Unmapped), links(mapped), bulletList(mapped.Unmapped), bulletList(mapped.MissingControls), len(changes.AddedEvidence), len(changes.RemovedEvidence), len(changes.ChangedEvidence), len(changes.AddedControls), len(changes.RemovedControls))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(content), 0o644)
}

func links(mapped mapping.Result) string {
	if len(mapped.Links) == 0 {
		return "_No explicit mappings found._"
	}
	text := ""
	for _, link := range mapped.Links {
		text += fmt.Sprintf("- %s → %s — %s\n", markdownCode(link.EvidencePath), markdownCode(link.ControlID), markdownText(link.Reason))
	}
	return text
}

func bulletList(items []string) string {
	if len(items) == 0 {
		return "_No unmapped evidence._"
	}
	text := ""
	for _, item := range items {
		text += "- " + markdownCode(item) + "\n"
	}
	return text
}

func markdownCode(value string) string {
	maxRun := 0
	currentRun := 0
	for _, character := range value {
		if character == '`' {
			currentRun++
			if currentRun > maxRun {
				maxRun = currentRun
			}
		} else {
			currentRun = 0
		}
	}
	fence := strings.Repeat("`", maxRun+1)
	return fence + " " + value + " " + fence
}

func markdownText(value string) string {
	return strings.NewReplacer("\\", "\\\\", "`", "\\`", "*", "\\*", "_", "\\_", "[", "\\[", "]", "\\]").Replace(value)
}
