package identifier

import (
	"fmt"
	"go/ast"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
)

func legacyCheck(
	fset *token.FileSet, fc pass.FileChange, file *ast.File, reporter finding.Reporter,
) []finding.Finding {
	var findings []finding.Finding
	checker := legacyChecker{
		index: newLegacyIndex(file),
		emit: func(pos token.Pos, msg, suggestion string) {
			findings = append(
				findings,
				reporter.At(fc.Path, fset.Position(pos).Line, msg, suggestion),
			)
		},
	}
	checker.run()
	return findings
}

func tuplesOf(found []finding.Finding) []string {
	tuples := make([]string, 0, len(found))
	for _, item := range found {
		tuples = append(tuples, fmt.Sprintf("%s|%d|%s|%s|%s",
			item.File, item.Line, item.Severity, item.Message, item.Suggestion))
	}
	slices.Sort(tuples)
	return tuples
}

func oracleCorpus(t *testing.T) map[string][]byte {
	t.Helper()

	files := map[string][]byte{
		"seq.go": []byte(
			"package p\n\nfunc run(item1, item2 int) {\n\tvalue1 := 1\n\tvalue2 := 2\n" +
				"\tvar sha256 = 1\n\ttotal := 0\n\ttotal = 1\n\ttotal0 := 2\n" +
				"\t_, _, _, _ = value1, value2, sha256, total0\n}\n",
		),
		"noise.go": []byte(
			"package p\n\ntype Data struct{}\n\nfunc run(data int, helper Helper) {\n" +
				"\tmanager := NewManager()\n\ttemp := NewOther()\n\tinfo := &Info{}\n\tvar thing Thing\n" +
				"\tvar stuff, misc = f()\n\tswitch util := any(1).(type) {\n\t}\n\tfn := func(tmp int) {}\n" +
				"\tfor dummy := range data {\n\t}\n\t_, _, _, _, _ = manager, temp, info, thing, fn\n}\n",
		),
		"hungarian.go": []byte("package p\n\n" +
			"func (strName *T) run(lpszPath string, nCount int, bFlag bool) (uValue int) {\n" +
			"\thHandle := 1\n\tdwSize := 2\n\tidSelector := 3\n" +
			"\t_, _, _ = hHandle, dwSize, idSelector\n\treturn\n}\n"),
	}
	walk := func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		skipped := []string{".git", "testdata", "generated"}
		if entry.IsDir() && slices.Contains(skipped, entry.Name()) {
			return filepath.SkipDir
		}
		if entry.IsDir() || !strings.HasSuffix(path, ".go") {
			return nil
		}
		src, readErr := os.ReadFile(path)
		files[path] = src
		return readErr
	}
	if err := filepath.WalkDir("../../../..", walk); err != nil || len(files) < 500 {
		t.Fatalf("read %d files, err %v", len(files), err)
	}
	return files
}
