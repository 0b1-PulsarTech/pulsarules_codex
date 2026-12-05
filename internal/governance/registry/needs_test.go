package registry

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

type goldenEntry struct {
	ID        string   `json:"id"`
	Group     string   `json:"group,omitempty"`
	Scope     string   `json:"scope"`
	Internal  bool     `json:"internal,omitempty"`
	Needs     []string `json:"needs,omitempty"`
	Languages []string `json:"languages,omitempty"`
}

func catalogGolden() ([]byte, error) {
	var out bytes.Buffer
	for _, listing := range Catalog() {
		entry := goldenEntry{
			ID: listing.ID, Group: listing.Group, Scope: listing.Scope,
			Internal: listing.Internal, Needs: listing.Needs.Names(),
		}
		for _, lang := range listing.Languages {
			entry.Languages = append(entry.Languages, string(lang))
		}
		line, err := json.Marshal(entry)
		if err != nil {
			return nil, err
		}
		out.Write(line)
		out.WriteByte('\n')
	}
	return out.Bytes(), nil
}

func TestCatalog_Golden(t *testing.T) {
	t.Parallel()

	got, err := catalogGolden()
	if err != nil {
		t.Fatalf("catalogGolden() error = %v", err)
	}
	path := filepath.Join("testdata", "catalog.golden.json")
	if os.Getenv("UPDATE_GOLDEN") != "" {
		if err = os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatalf("mkdir: %v", err)
		}
		if err = os.WriteFile(path, got, 0o644); err != nil {
			t.Fatalf("write golden: %v", err)
		}
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read golden: %v", err)
	}
	if string(got) != string(want) {
		t.Errorf("catalog differs from %s; rerun with UPDATE_GOLDEN=1 and review the diff", path)
	}
}
