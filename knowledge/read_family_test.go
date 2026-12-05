package knowledge

import (
	"io/fs"
	"os"
	"strings"
	"testing"
	"testing/fstest"
)

func fixtureStandards(tb testing.TB) fstest.MapFS {
	tb.Helper()

	root := os.DirFS("family/testdata/fixture")
	files := fstest.MapFS{}
	err := fs.WalkDir(root, ".", func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil || entry.IsDir() {
			return walkErr
		}
		raw, readErr := fs.ReadFile(root, path)
		files[path] = &fstest.MapFile{Data: raw}
		return readErr
	})
	if err != nil {
		tb.Fatalf("read fixture: %v", err)
	}
	return files
}

func TestReadFamilies_Generates(t *testing.T) {
	t.Parallel()

	idx, err := readIndex(fixtureStandards(t), kindsOptional)
	if err != nil {
		t.Fatalf("readIndex: %v", err)
	}
	want, err := os.ReadFile("family/testdata/fixture/golden/demo-go.md")
	if err != nil {
		t.Fatal(err)
	}
	if got := idx.Body(KindRule, "demo-go"); got != string(want) {
		t.Errorf("demo-go body differs from golden:\n%s", got)
	}
	rule, ok := idx.Rule("demo-go")
	if !ok || rule.Path != "rules/domain/demo-go.md" || rule.Name != "Demo Go" {
		t.Errorf("rule = %+v, ok = %v, want the target path and name", rule, ok)
	}
	if got := idx.Summary(KindRule, "demo-go"); got != "A fixture rule that mirrors the Go shape." {
		t.Errorf("summary = %q", got)
	}
	if got := idx.BodyOffset(KindRule, "demo-go"); got != 0 {
		t.Errorf("offset = %d, want 0", got)
	}
	for _, id := range []string{"demo-dart", "demo-dart-named"} {
		if !idx.RuleExists(id) {
			t.Errorf("rule %q missing", id)
		}
	}
	if len(idx.Families) != 1 || len(idx.Families[0].Members) != 3 {
		t.Errorf("families = %+v, want one family of three members", idx.Families)
	}
}

func TestReadFamilies_Position(t *testing.T) {
	t.Parallel()

	idx, err := readIndex(fixtureStandards(t), kindsOptional)
	if err != nil {
		t.Fatalf("readIndex: %v", err)
	}
	lines := strings.Split(idx.Body(KindRule, "demo-go"), "\n")
	for pos, line := range lines {
		if !strings.HasPrefix(line, "1. A function returns") {
			continue
		}
		want := "families/demo/base.md:18"
		if got := idx.Position(KindRule, "demo-go", pos+1); got != want {
			t.Errorf("position = %q, want %q", got, want)
		}
		return
	}
	t.Fatal("clause 1 not found in the body")
}

func TestReadFamilies_Failures(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		mutate func(fstest.MapFS)
		want   string
	}{
		{"duplicate with a hand rule", func(files fstest.MapFS) {
			files["rules/hand.md"] = &fstest.MapFile{Data: []byte(
				"---\nid: demo-go\nname: Hand\ndescription: d\n---\n\n# Hand\n\n> s\n",
			)}
		}, `duplicate rules id "demo-go"`},
		{"family directory name differs", func(files fstest.MapFS) {
			files["families/other/base.md"] = files["families/demo/base.md"]
		}, `family "demo" in a directory named "other"`},
		{"language folder not listed", func(files fstest.MapFS) {
			files["families/demo/rust/demo-rs.md"] = files["families/demo/go/demo-go.md"]
		}, `language folder "rust"`},
		{"missing base", func(files fstest.MapFS) {
			delete(files, "families/demo/base.md")
		}, "base.md"},
		{"target outside rules", func(files fstest.MapFS) {
			text := string(files["families/demo/go/demo-go.md"].Data)
			text = strings.Replace(text, "target: rules/", "target: elsewhere/", 1)
			files["families/demo/go/demo-go.md"] = &fstest.MapFile{Data: []byte(text)}
		}, "target"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			files := fixtureStandards(t)
			testCase.mutate(files)
			_, err := readIndex(files, kindsOptional)
			if err == nil || !strings.Contains(err.Error(), testCase.want) {
				t.Fatalf("err = %v, want containing %q", err, testCase.want)
			}
		})
	}
}

func TestReadOverlayIndex_RefusesFamilies(t *testing.T) {
	t.Parallel()

	_, err := readOverlayIndex(fixtureStandards(t))
	if err == nil || !strings.Contains(err.Error(), "overlays may not carry families") {
		t.Fatalf("err = %v, want the overlay families refusal", err)
	}
}
