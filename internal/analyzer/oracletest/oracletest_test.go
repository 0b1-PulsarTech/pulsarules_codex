package oracletest

import (
	"slices"
	"testing"
)

func TestNewSyntheticCorpusHoldsOnlyTheGivenFiles(t *testing.T) {
	t.Parallel()

	files := map[string]string{
		"/work/acme/b_test.go": "package acme\n",
		"/work/acme/a.go":      "package acme\n",
	}
	got := NewSyntheticCorpus(t, files).Paths
	want := []string{"/work/acme/a.go", "/work/acme/b_test.go"}
	if !slices.Equal(got, want) {
		t.Fatalf("paths = %v, want %v", got, want)
	}
}
