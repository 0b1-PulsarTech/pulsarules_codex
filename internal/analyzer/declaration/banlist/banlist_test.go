package banlist

import (
	"slices"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

func names(entries []Entry) []string {
	got := make([]string, 0, len(entries))
	for _, entry := range entries {
		got = append(got, entry.Name+"|"+entry.Message)
	}
	return got
}

func TestDecode(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name        string
		raw         any
		want        []string
		wantProblem string
	}{
		{"unset", nil, nil, ""},
		{"comma text", "acme/old, acme/legacy", []string{"acme/old|", "acme/legacy|"}, ""},
		{"plain strings", []string{"a", "b"}, []string{"a|", "b|"}, ""},
		{"any strings", []any{"a", "b"}, []string{"a|", "b|"}, ""},
		{
			"mixed entries",
			[]any{"a", map[string]any{"path": "b", "message": "use c"}},
			[]string{"a|", "b|use c"},
			"",
		},
		{
			"typed maps",
			[]map[string]any{{"path": "b", "message": "use c"}},
			[]string{"b|use c"},
			"",
		},
		{"missing name", []any{map[string]any{"message": "x"}}, nil, "path"},
		{"unknown key", []any{map[string]any{"path": "a", "mesage": "x"}}, nil, "mesage"},
		{"bad item", []any{3}, nil, "entry 0"},
		{"not a list", 3, nil, "want a list"},
		{"bad files glob", []any{map[string]any{"path": "a", "files": "[x"}}, nil, "files"},
		{"bad glob", []any{map[string]any{"path": "a", "allow": "[x"}}, nil, "allow"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got, problem := Decode(testCase.raw, "path")
			if !slices.Equal(names(got), testCase.want) && testCase.want != nil {
				t.Fatalf("entries = %q, want %q", names(got), testCase.want)
			}
			if !strings.Contains(problem, testCase.wantProblem) ||
				(testCase.wantProblem == "") != (problem == "") {
				t.Fatalf("problem = %q, want %q", problem, testCase.wantProblem)
			}
		})
	}
}

func TestTextItems(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		text string
		want []any
	}{
		{"splits and trims", "a, b ,c", []any{"a", "b", "c"}},
		{"drops empty parts", ", a,, b,", []any{"a", "b"}},
		{"blank text", "  ", nil},
		{"empty text", "", nil},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := TextItems(testCase.text); !slices.Equal(got, testCase.want) {
				t.Fatalf("TextItems(%q) = %q, want %q", testCase.text, got, testCase.want)
			}
		})
	}
}

func TestEntry_Allows(t *testing.T) {
	t.Parallel()

	got, problem := Decode([]any{
		map[string]any{"path": "a", "allow": []any{"src/lib/framework/**", "**/*.stories.ts"}},
		"b",
		map[string]any{"path": "c", "files": []any{"**/domain/**"}},
	}, "path")
	if problem != "" || len(got) != 3 {
		t.Fatalf("entries = %+v, problem %q", got, problem)
	}
	allowCases := []struct {
		entry int
		path  string
		want  bool
	}{
		{0, "src/lib/framework/x.ts", true},
		{0, "src/routes/x.ts", false},
		{0, "src/a.stories.ts", true},
		{2, "internal/domain/x.go", false},
		{2, "internal/infra/x.go", true},
		{1, "src/lib/framework/x.ts", false},
	}
	for _, testCase := range allowCases {
		if has := got[testCase.entry].Allows(testCase.path); has != testCase.want {
			t.Errorf("entry %d Allows(%q) = %v", testCase.entry, testCase.path, has)
		}
	}
}

func TestIsWithin(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name, path, root string
		lang             language.ID
		want             bool
	}{
		{"same path", "statsd", "statsd", language.Python, true},
		{"python submodule", "statsd.client", "statsd", language.Python, true},
		{"python longer name", "statsdata", "statsd", language.Python, false},
		{"go subpath", "example.com/otel/trace", "example.com/otel", language.Go, true},
		{"go longer name", "example.com/otelgin", "example.com/otel", language.Go, false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := IsWithin(testCase.path, testCase.root, testCase.lang); got != testCase.want {
				t.Fatalf("IsWithin() = %t, want %t", got, testCase.want)
			}
		})
	}
}
