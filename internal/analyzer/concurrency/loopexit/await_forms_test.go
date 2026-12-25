package loopexit

import (
	"io/fs"
	"maps"
	"os"
	"path"
	"slices"
	"strconv"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/dartfixture"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/langfixture"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/source"
)

func tree(t *testing.T, root string) map[string]string {
	t.Helper()
	files := map[string]string{}
	disk := os.DirFS(root)
	err := fs.WalkDir(disk, ".", func(name string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		content, readErr := fs.ReadFile(disk, name)
		files[name] = string(content)
		return readErr
	})
	if err != nil {
		t.Fatalf("read %s: %v", root, err)
	}
	return files
}

func marked(name, content string) []string {
	var spots []string
	for index, line := range strings.Split(content, "\n") {
		if strings.Contains(line, "BAD") {
			spots = append(spots, name+":"+strconv.Itoa(index+1))
		}
	}
	return spots
}

func TestAnalyzer_UnawaitedForms(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		build func(*testing.T, map[string]string) *pass.Context
	}{
		{name: "py", build: langfixture.Context},
		{name: "ts", build: langfixture.Context},
		{name: "pyroots", build: langfixture.Context},
		{name: "dart", build: dartfixture.Context},
	}
	for _, testCase := range testCases {
		root := path.Join("testdata", "await", "forms", testCase.name)
		shared := tree(t, path.Join(root, "shared"))
		for name, content := range tree(t, root) {
			if strings.HasPrefix(name, "shared/") {
				continue
			}
			t.Run(testCase.name+" "+name, func(t *testing.T) {
				t.Parallel()

				files := map[string]string{name: content}
				maps.Copy(files, shared)
				want := marked(name, content)
				disk := fstest.MapFS{}
				for file, text := range files {
					disk[file] = &fstest.MapFile{Data: []byte(text)}
				}
				ctx := testCase.build(t, files)
				ctx.Sources = source.NewFSProvider(disk, ".", source.SkipSet{})
				got := langfixture.Spots(NewAnalyzer().Analyze(ctx))
				if !slices.Equal(got, want) {
					t.Fatalf("hits = %v, want %v", got, want)
				}
			})
		}
	}
}
