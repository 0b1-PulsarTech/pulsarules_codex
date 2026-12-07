package baseline

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
)

const DefaultName = ".pulsarules-baseline.json"

var ErrCountMismatch = errors.New("baseline count does not match its entries")

type File struct {
	Count   int     `json:"count"`
	Entries []Entry `json:"entries"`
}

func Build(hits []finding.Finding, src Source) []Entry {
	entries := make([]Entry, 0, len(hits))
	for _, hit := range hits {
		entries = append(entries, Fingerprint(hit, src))
	}
	slices.SortFunc(entries, less)
	return entries
}

func Encode(entries []Entry) ([]byte, error) {
	sorted := slices.Clone(entries)
	slices.SortFunc(sorted, less)
	if sorted == nil {
		sorted = []Entry{}
	}
	encoded, err := json.MarshalIndent(File{Count: len(sorted), Entries: sorted}, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("encode baseline: %w", err)
	}
	return append(encoded, '\n'), nil
}

func Decode(encoded []byte) (File, error) {
	var file File
	if err := json.Unmarshal(encoded, &file); err != nil {
		return File{}, fmt.Errorf("decode baseline: %w", err)
	}
	if file.Count != len(file.Entries) {
		return File{}, fmt.Errorf("%w: %d vs %d", ErrCountMismatch, file.Count, len(file.Entries))
	}
	slices.SortFunc(file.Entries, less)
	return file, nil
}
