package projectfacts

import (
	"path/filepath"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

func TestResolver_HasLanguage(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		id   language.ID
		want bool
	}{
		{"detected", language.Go, true},
		{"absent", language.Dart, false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			res := New(Inputs{Root: goProject(t)})
			if got := res.HasLanguage(testCase.id); got != testCase.want {
				t.Errorf("HasLanguage(%q) = %v, want %v", testCase.id, got, testCase.want)
			}
		})
	}
}

func TestLanguages_Nearest(t *testing.T) {
	t.Parallel()

	root := goProject(t)
	writeFile(t, filepath.Join(root, "dart_app", "pubspec.yaml"), "name: app\n")
	writeFile(t, filepath.Join(root, "dart_app", "lib", "main.dart"), "void main() {}\n")
	langs, err := New(Inputs{Root: root}).Languages()
	if err != nil {
		t.Fatalf("Languages() = %v", err)
	}
	both := []language.ID{language.Go, language.Dart}
	testCases := []struct {
		name   string
		rel    string
		ids    []language.ID
		want   language.ID
		wantOK bool
	}{
		{"nested module is nearer", "dart_app/lib", both, language.Dart, true},
		{"root module outside the nested one", "internal", both, language.Go, true},
		{"the root itself", ".", both, language.Go, true},
		{"only one candidate", "dart_app/lib", []language.ID{language.Go}, language.Go, true},
		{"no candidate covers it", "internal", []language.ID{language.Dart}, "", false},
		{"no candidates", "internal", nil, "", false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got, ok := langs.Nearest(testCase.rel, testCase.ids)
			if got != testCase.want || ok != testCase.wantOK {
				t.Errorf("Nearest(%q) = %q %v, want %q %v",
					testCase.rel, got, ok, testCase.want, testCase.wantOK)
			}
		})
	}
}

func TestLanguages_NearestTiesAreDoubt(t *testing.T) {
	t.Parallel()

	root := goProject(t)
	writeFile(t, filepath.Join(root, "pubspec.yaml"), "name: app\n")
	writeFile(t, filepath.Join(root, "lib", "main.dart"), "void main() {}\n")
	langs, err := New(Inputs{Root: root}).Languages()
	if err != nil {
		t.Fatalf("Languages() = %v", err)
	}
	got, ok := langs.Nearest("lib", []language.ID{language.Go, language.Dart})
	if ok {
		t.Errorf("Nearest tied at the root = %q, want no answer", got)
	}
}
