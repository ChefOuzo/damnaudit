package ingest

import (
	"os"
	"path/filepath"
	"testing"
)

func TestScanFingerprintsAndSortsFiles(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "b.txt"), []byte("b"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "a.csv"), []byte("a"), 0o644); err != nil {
		t.Fatal(err)
	}
	catalog, err := Scan(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(catalog.Files) != 2 || catalog.Files[0].Path != "a.csv" {
		t.Fatalf("unexpected catalog: %#v", catalog)
	}
	if len(catalog.Files[0].SHA256) != 64 {
		t.Fatalf("expected SHA-256 fingerprint, got %q", catalog.Files[0].SHA256)
	}
}
