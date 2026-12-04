package lintconfig

import (
	"errors"
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs"
)

type fakeRepo struct {
	numstat    []vcs.NumstatEntry
	numstatErr error
	merging    bool
	mergeErr   error
	head       map[string]string
	staged     map[string]string
}

func (repo fakeRepo) StagedNumstat() ([]vcs.NumstatEntry, error) {
	return repo.numstat, repo.numstatErr
}

func (repo fakeRepo) IsMerging() (bool, error) { return repo.merging, repo.mergeErr }

func (repo fakeRepo) Blob(side vcs.Side, path string) (string, error) {
	blobs := repo.head
	if side == vcs.Staged {
		blobs = repo.staged
	}
	text, ok := blobs[path]
	if !ok {
		return "", errors.New("missing blob")
	}
	return text, nil
}

type analyzeCase struct {
	name     string
	repo     fakeRepo
	nilRepo  bool
	wantFile []string
}

func changed(paths ...string) []vcs.NumstatEntry {
	entries := make([]vcs.NumstatEntry, 0, len(paths))
	for _, path := range paths {
		entries = append(entries, vcs.NumstatEntry{Path: path, Added: 1})
	}
	return entries
}

func languageAnalyzeCases() []analyzeCase {
	return []analyzeCase{
		{
			name: "tsconfig strictness turned off",
			repo: fakeRepo{
				numstat: changed("web/tsconfig.json"),
				head: map[string]string{
					"web/tsconfig.json": "{\"compilerOptions\": {\"strict\": true}}",
				},
				staged: map[string]string{
					"web/tsconfig.json": "{\"compilerOptions\": {\"strict\": false}}",
				},
			},
			wantFile: []string{"web/tsconfig.json"},
		},
		{
			name: "ruff ignore added in pyproject",
			repo: fakeRepo{
				numstat: changed("pyproject.toml"),
				head:    map[string]string{},
				staged:  map[string]string{"pyproject.toml": "[tool.ruff]\nignore = [\"E501\"]\n"},
			},
			wantFile: []string{"pyproject.toml"},
		},
	}
}

func analyzeCases() []analyzeCase {
	return []analyzeCase{
		{name: "nil repo", nilRepo: true},
		{
			name: "golangci disable added",
			repo: fakeRepo{
				numstat: changed(".golangci.yml"),
				head:    map[string]string{".golangci.yml": "linters:\n  disable: []\n"},
				staged:  map[string]string{".golangci.yml": "linters:\n  disable: [gosec]\n"},
			},
			wantFile: []string{".golangci.yml"},
		},
		{
			name: "pulsarules severity off",
			repo: fakeRepo{
				numstat: changed("sub/.pulsarules.yaml"),
				head:    map[string]string{},
				staged: map[string]string{
					"sub/.pulsarules.yaml": "analyzers:\n  naming:\n    severity: \"off\"\n",
				},
			},
			wantFile: []string{"sub/.pulsarules.yaml"},
		},
		{
			name: "rename reads the old head path",
			repo: fakeRepo{
				numstat: []vcs.NumstatEntry{{Path: ".golangci.yaml", OldPath: ".golangci.yml"}},
				head:    map[string]string{".golangci.yml": "linters:\n  disable: [gosec]\n"},
				staged:  map[string]string{".golangci.yaml": "linters:\n  disable: [gosec]\n"},
			},
		},
		{
			name: "unrelated file",
			repo: fakeRepo{
				numstat: changed("main.go"),
				staged:  map[string]string{"main.go": "package main"},
			},
		},
		{
			name: "merge in progress",
			repo: fakeRepo{
				numstat: changed(".golangci.yml"),
				merging: true,
				staged:  map[string]string{".golangci.yml": "linters:\n  disable: [gosec]\n"},
			},
		},
		{name: "merge state unreadable", repo: fakeRepo{mergeErr: errors.New("git")}},
		{name: "numstat unreadable", repo: fakeRepo{numstatErr: errors.New("git")}},
		{
			name: "binary entry skipped",
			repo: fakeRepo{numstat: []vcs.NumstatEntry{{Path: ".golangci.yml", Binary: true}}},
		},
		{
			name: "deleted config has no staged blob",
			repo: fakeRepo{numstat: changed(".golangci.yml")},
		},
		{
			name: "invalid staged yaml",
			repo: fakeRepo{
				numstat: changed(".golangci.yml"),
				staged:  map[string]string{".golangci.yml": "a: ["},
			},
		},
	}
}

func TestAnalyzer_Analyze(t *testing.T) {
	t.Parallel()

	testCases := slices.Concat(analyzeCases(), languageAnalyzeCases())
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			analyzer := NewAnalyzer(testCase.repo)
			if testCase.nilRepo {
				analyzer = NewAnalyzer(nil)
			}
			findings := analyzer.Analyze(nil)
			if len(findings) != len(testCase.wantFile) {
				t.Fatalf(
					"got %d findings %v, want %d",
					len(findings),
					findings,
					len(testCase.wantFile),
				)
			}
			for idx, want := range testCase.wantFile {
				if findings[idx].File != want || findings[idx].AnalyzerID != ID {
					t.Fatalf("finding %d = %+v, want file %s", idx, findings[idx], want)
				}
			}
		})
	}
}
