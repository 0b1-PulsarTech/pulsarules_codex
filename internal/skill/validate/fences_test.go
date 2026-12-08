package validate

import (
	"slices"
	"strings"
	"testing"
)

func TestFences(t *testing.T) {
	t.Parallel()

	type key struct {
		lang, attrs, label, text string
		line                     int
	}
	keyOf := func(fence Fence) key {
		return key{fence.Lang, strings.Join(fence.Attrs, " "), fence.Label, fence.Text, fence.Line}
	}
	body := "intro\n\nBad:\n\n```ts nocompile\nlet a = 1;\n```\n\n```python\nb = 2\n```\n"
	want := []key{
		{"ts", "nocompile", "Bad:", "let a = 1;", 5},
		{"python", "", "", "b = 2", 9},
	}
	got := make([]key, 0, len(want))
	for _, fence := range Fences(body) {
		got = append(got, keyOf(fence))
	}
	if !slices.Equal(got, want) {
		t.Errorf("fences = %+v, want %+v", got, want)
	}
}
