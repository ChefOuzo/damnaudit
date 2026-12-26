package diff

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"

	"damnaudit/internal/ingest"
	"damnaudit/internal/mapping"
)

type Snapshot struct {
	Catalog ingest.Catalog `json:"catalog"`
	Mapping mapping.Result `json:"mapping"`
}

type Result struct {
	AddedEvidence   []string `json:"added_evidence"`
	RemovedEvidence []string `json:"removed_evidence"`
	ChangedEvidence []string `json:"changed_evidence"`
	AddedControls   []string `json:"added_controls"`
	RemovedControls []string `json:"removed_controls"`
}

func Compare(current Snapshot, previous Snapshot) Result {
	currentFiles, previousFiles := fileHashes(current.Catalog), fileHashes(previous.Catalog)
	result := Result{}
	for path, hash := range currentFiles {
		old, exists := previousFiles[path]
		if !exists {
			result.AddedEvidence = append(result.AddedEvidence, path)
		} else if old != hash {
			result.ChangedEvidence = append(result.ChangedEvidence, path)
		}
	}
	for path := range previousFiles {
		if _, exists := currentFiles[path]; !exists {
			result.RemovedEvidence = append(result.RemovedEvidence, path)
		}
	}
	result.AddedControls = difference(current.Mapping.Controls, previous.Mapping.Controls)
	result.RemovedControls = difference(previous.Mapping.Controls, current.Mapping.Controls)
	sort.Strings(result.AddedEvidence)
	sort.Strings(result.RemovedEvidence)
	sort.Strings(result.ChangedEvidence)
	return result
}

func ReadSnapshot(path string) (Snapshot, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Snapshot{}, err
	}
	var snapshot Snapshot
	if err := json.Unmarshal(data, &snapshot); err != nil {
		return Snapshot{}, err
	}
	return snapshot, nil
}

func WriteSnapshot(path string, snapshot Snapshot) error {
	data, err := json.MarshalIndent(snapshot, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, append(data, '\n'), 0o644)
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

func fileHashes(catalog ingest.Catalog) map[string]string {
	result := make(map[string]string, len(catalog.Files))
	for _, file := range catalog.Files {
		result[file.Path] = file.SHA256
	}
	return result
}

func difference(left, right []string) []string {
	seen := map[string]bool{}
	for _, item := range right {
		seen[item] = true
	}
	var result []string
	for _, item := range left {
		if !seen[item] {
			result = append(result, item)
		}
	}
	sort.Strings(result)
	return result
}
