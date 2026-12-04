package clone

import (
	"fmt"
	"io/fs"
	"os"
	"slices"
	"strings"
	"testing"
)

func oracleCorpus(t *testing.T) map[string]string {
	t.Helper()

	const analyzerRoot = "../.."
	const minFiles = 100
	files := copies(helperBody, "aa", "bb", "cc")
	root := os.DirFS(analyzerRoot)
	walkErr := fs.WalkDir(root, ".", func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || !strings.HasSuffix(path, ".go") {
			return err
		}
		content, readErr := fs.ReadFile(root, path)
		files["real/"+path] = string(content)
		return readErr
	})
	if walkErr != nil {
		t.Fatalf("walk: %v", walkErr)
	}
	if len(files) < minFiles {
		t.Fatalf("oracle corpus has %d files, want at least %d", len(files), minFiles)
	}
	return files
}

func renderGroups(groups []group) []string {
	rows := make([]string, 0, len(groups))
	for _, item := range groups {
		sites := make([]string, 0, len(item.sites))
		for _, found := range item.sites {
			sites = append(
				sites,
				fmt.Sprintf("%s|%s|%s|%d", found.file, found.dir, found.name, found.line),
			)
		}
		slices.Sort(sites)
		rows = append(rows, strings.Join(sites, ";"))
	}
	slices.Sort(rows)
	return rows
}

func TestCollect_MatchesTheGoASTWalk(t *testing.T) {
	t.Parallel()

	files := oracleCorpus(t)
	testCases := []struct {
		name          string
		minStatements int
		allowed       []string
	}{
		{"default threshold", 4, nil},
		{"low threshold", 1, nil},
		{"allow list", 2, []string{"formatTime", "NewAnalyzer", "Describe"}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			ctx := goContext(files)
			legacy := renderGroups(legacyCollect(ctx, testCase.minStatements, testCase.allowed))
			current := renderGroups(collect(ctx, testCase.minStatements, testCase.allowed))
			if len(legacy) == 0 {
				t.Fatal("legacy walk yields no groups; the comparison proves nothing")
			}
			if !slices.Equal(legacy, current) {
				t.Fatalf(
					"IR groups differ from the go/ast walk:\nlegacy %q\ncurrent %q",
					legacy,
					current,
				)
			}
		})
	}
}
