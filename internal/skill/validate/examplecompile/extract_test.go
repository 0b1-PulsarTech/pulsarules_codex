package examplecompile

import (
	"fmt"
	"slices"
	"testing"
)

func at(line int) string { return fmt.Sprintf("doc.md:%d", line) }

func TestExtract(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		body string
		want []Lang
	}{
		{"ts good", "Good:\n\n```ts\nconst a = 1;\n```\n", []Lang{TypeScript}},
		{"bad label skipped", "Bad:\n\n```ts\nconst a = 1;\n```\n", nil},
		{"bad comment skipped", "```python\n# bad: x\nx = 1\n```\n", nil},
		{"nocompile attr skipped", "```dart nocompile\nvar a = 1;\n```\n", nil},
		{"go ignored", "```go\nvar a = 1\n```\n", nil},
		{"typescript alias", "```typescript\nconst a = 1;\n```\n", []Lang{TypeScript}},
		{"py alias", "```py\nx = 1\n```\n", []Lang{Python}},
		{"dart", "```dart\nvar a = 1;\n```\n", []Lang{Dart}},
		{
			"label only binds the next fence",
			"Bad:\n\n```ts\nx\n```\n```ts\ny\n```\n",
			[]Lang{TypeScript},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			var got []Lang
			for _, example := range Extract(testCase.body, at) {
				got = append(got, example.Lang)
			}
			if !slices.Equal(got, testCase.want) {
				t.Errorf("langs = %v, want %v", got, testCase.want)
			}
		})
	}
}

func TestExtractLocatesTextLines(t *testing.T) {
	t.Parallel()

	got := Extract("intro\n```ts\nconst a = 1;\nconst b = 2;\n```\n", at)
	if len(got) != 1 {
		t.Fatalf("examples = %d, want 1", len(got))
	}
	if want := "doc.md:3"; got[0].Locate(1) != want {
		t.Errorf("line 1 at %q, want %q", got[0].Locate(1), want)
	}
	if want := "doc.md:4"; got[0].Locate(2) != want {
		t.Errorf("line 2 at %q, want %q", got[0].Locate(2), want)
	}
}
