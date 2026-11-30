package projectfacts

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/projectfile"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language/detect"
)

func TestLanguages_Resolution(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name       string
		override   []string
		config     *projectfile.File
		wantSet    []string
		wantOrigin Origin
	}{
		{name: "detection by default", wantSet: []string{"go"}, wantOrigin: OriginDetected},
		{
			name:       "config list beats detection",
			config:     &projectfile.File{Languages: []string{"dart"}},
			wantSet:    []string{"dart"},
			wantOrigin: OriginConfig,
		},
		{
			name:       "flag beats config",
			override:   []string{"python"},
			config:     &projectfile.File{Languages: []string{"dart"}},
			wantSet:    []string{"python"},
			wantOrigin: OriginFlag,
		},
		{
			name:       "exclude applies after the flag",
			override:   []string{"go", "dart"},
			config:     &projectfile.File{ExcludeLanguages: []string{"dart"}},
			wantSet:    []string{"go"},
			wantOrigin: OriginFlag,
		},
		{
			name:       "exclude applies after detection",
			config:     &projectfile.File{ExcludeLanguages: []string{"go"}},
			wantSet:    []string{},
			wantOrigin: OriginDetected,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			root := goProject(t)
			res := New(Inputs{Root: root, Config: testCase.config, Override: testCase.override})

			got, err := res.Languages()
			if err != nil {
				t.Fatalf("Languages() = %v", err)
			}
			if !slices.Equal(got.Set.Strings(), testCase.wantSet) ||
				got.Origin != testCase.wantOrigin {
				t.Errorf("got %v origin %q, want %v origin %q",
					got.Set.Strings(), got.Origin, testCase.wantSet, testCase.wantOrigin)
			}
			if !got.Detected.Has("go") {
				t.Errorf("Detected = %v, want the raw detection to keep go", got.Detected.Strings())
			}
			if _, statErr := os.Stat(filepath.Join(root, detect.ConfigFileName)); statErr == nil {
				t.Errorf("%s was written", detect.ConfigFileName)
			}
		})
	}
}

func TestLanguages_BadNamesFail(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name     string
		override []string
		config   *projectfile.File
	}{
		{name: "flag", override: []string{"klingon"}},
		{name: "config", config: &projectfile.File{Languages: []string{"klingon"}}},
		{name: "exclude", config: &projectfile.File{ExcludeLanguages: []string{"klingon"}}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			res := New(
				Inputs{Root: goProject(t), Config: testCase.config, Override: testCase.override},
			)
			if _, err := res.Languages(); err == nil {
				t.Error("Languages() = nil error, want one")
			}
		})
	}
}

func TestLanguages_GoWorkModules(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	writeFile(t, filepath.Join(root, "go.work"), "go 1.27\n\nuse (\n\t./apps/a\n\t./cmd/b\n)\n")
	for _, dir := range []string{"apps/a", "cmd/b"} {
		writeFile(t, filepath.Join(root, dir, "go.mod"), "module example.test/"+dir+"\n\ngo 1.27\n")
		writeFile(t, filepath.Join(root, dir, "main.go"), "package main\n")
	}

	got, err := New(Inputs{Root: root}).Languages()
	if err != nil {
		t.Fatalf("Languages() = %v", err)
	}
	if roots := got.Modules.Roots(
		"go",
	); !slices.Contains(roots, "apps/a") ||
		!slices.Contains(roots, "cmd/b") {
		t.Errorf("roots = %v, want apps/a and cmd/b", roots)
	}
	if mod, ok := got.ModuleFor("cmd/b/x/y.go", "go"); !ok || mod != "cmd/b" {
		t.Errorf("ModuleFor = %q %v, want cmd/b", mod, ok)
	}
	if _, ok := got.ModuleFor("apps/a/x.go", "dart"); ok {
		t.Error("ModuleFor answered for a language outside the set")
	}
}

type fakeLister struct{ files []string }

func (lister fakeLister) ListFiles() ([]string, error) { return lister.files, nil }

func TestLanguages_UsesTheLister(t *testing.T) {
	t.Parallel()

	lister := fakeLister{files: []string{"packages/x/pubspec.yaml", "packages/x/lib/x.dart"}}
	got, err := New(Inputs{Root: t.TempDir(), Lister: lister}).Languages()
	if err != nil {
		t.Fatalf("Languages() = %v", err)
	}
	if !got.Has("dart") || !slices.Equal(got.Modules.Roots("dart"), []string{"packages/x"}) {
		t.Errorf(
			"set %v roots %v, want dart at packages/x",
			got.Set.Strings(),
			got.Modules.Roots("dart"),
		)
	}
}

type failingLister struct{}

func (failingLister) ListFiles() ([]string, error) { return nil, errors.New("not a repository") }

func TestLanguages_FailedListingWalksWithTheWalkSkips(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	writeFile(t, filepath.Join(root, "build", "go.mod"), "module example.test/acme\n")
	got, err := New(Inputs{Root: root, Lister: failingLister{}}).Languages()
	if err != nil {
		t.Fatalf("Languages() = %v", err)
	}
	if got.Has("go") {
		t.Errorf(
			"languages = %v, want none: a fallback walk must not enter build",
			got.Set.Strings(),
		)
	}
}

func TestLanguages_PlainIgnoresTheFlagAndAppliesTheExclude(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name      string
		override  []string
		exclude   []string
		wantPlain []string
	}{
		{name: "no flag", wantPlain: []string{"go"}},
		{name: "the flag does not move it", override: []string{"dart"}, wantPlain: []string{"go"}},
		{
			name: "the exclude applies", override: []string{"dart"},
			exclude: []string{"go"}, wantPlain: []string{},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			config := &projectfile.File{ExcludeLanguages: testCase.exclude}
			res := New(Inputs{Root: goProject(t), Config: config, Override: testCase.override})
			got, err := res.Languages()
			if err != nil {
				t.Fatalf("Languages() = %v", err)
			}
			if !slices.Equal(got.Plain.Strings(), testCase.wantPlain) {
				t.Errorf("Plain = %v, want %v", got.Plain.Strings(), testCase.wantPlain)
			}
		})
	}
}
