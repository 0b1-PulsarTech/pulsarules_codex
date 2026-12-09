package loadbefore

import (
	"errors"
	"slices"
	"testing"
)

func TestSpec_Check(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		spec    Spec
		wantErr error
	}{
		{"empty", Spec{}, nil},
		{
			"paths and commands",
			Spec{Paths: []string{"**/*_test.go"}, Commands: []string{"git commit"}},
			nil,
		},
		{"bad glob", Spec{Paths: []string{"**/[x"}}, ErrBadGlob},
		{"empty glob", Spec{Paths: []string{""}}, ErrBadGlob},
		{"blank command", Spec{Commands: []string{"  "}}, ErrEmptyCommand},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			if err := testCase.spec.Check(); !errors.Is(err, testCase.wantErr) {
				t.Fatalf("Check() = %v, want %v", err, testCase.wantErr)
			}
		})
	}
}

func TestSpec_MatchesPath(t *testing.T) {
	t.Parallel()

	spec := Spec{Paths: []string{"**/*_test.go", "cmd/**/main.go", "**/Containerfile*"}}
	testCases := []struct {
		name string
		rel  string
		want bool
	}{
		{"root test file", "x_test.go", true},
		{"nested test file", "internal/a/x_test.go", true},
		{"plain go file", "internal/a/x.go", false},
		{"main under cmd", "cmd/app/main.go", true},
		{"main elsewhere", "internal/main.go", false},
		{"containerfile", "build/Containerfile.dev", true},
		{"absolute path outside the project", "/opt/other/y_test.go", true},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			if got := spec.MatchesPath(testCase.rel); got != testCase.want {
				t.Fatalf("MatchesPath(%q) = %v, want %v", testCase.rel, got, testCase.want)
			}
		})
	}
}

func TestSpec_CommandWords(t *testing.T) {
	t.Parallel()

	got := Spec{Commands: []string{"git  commit", "git rebase"}}.CommandWords()
	want := [][]string{{"git", "commit"}, {"git", "rebase"}}
	if !slices.EqualFunc(got, want, slices.Equal) {
		t.Fatalf("CommandWords() = %q, want %q", got, want)
	}
}
