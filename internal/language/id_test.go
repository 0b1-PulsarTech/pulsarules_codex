package language

import (
	"slices"
	"testing"
)

func TestScriptLanguages(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		want []ID
	}{
		{"script family and helpers", []ID{Go, Python, TypeScript, JavaScript, Svelte, Dart}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := ScriptLanguages(); !slices.Equal(got, testCase.want) {
				t.Fatalf("ScriptLanguages() = %q, want %q", got, testCase.want)
			}
		})
	}
}

func TestIDIsScriptFamily(t *testing.T) {
	t.Parallel()
	testCases := []struct {
		id   ID
		want bool
	}{
		{id: TypeScript, want: true},
		{id: JavaScript, want: true},
		{id: Svelte, want: true},
		{id: Python, want: false},
		{id: Dart, want: false},
		{id: Go, want: false},
		{id: Vue, want: false},
	}
	for _, testCase := range testCases {
		if got := testCase.id.IsScriptFamily(); got != testCase.want {
			t.Errorf("%s: IsScriptFamily() = %v, want %v", testCase.id, got, testCase.want)
		}
	}
}

func TestIDGlobalObjects(t *testing.T) {
	t.Parallel()
	testCases := []struct {
		id   ID
		want []string
	}{
		{id: TypeScript, want: []string{"window", "globalThis", "self"}},
		{id: Svelte, want: []string{"window", "globalThis", "self"}},
		{id: Python, want: nil},
		{id: Go, want: nil},
		{id: Dart, want: nil},
	}
	for _, testCase := range testCases {
		if got := testCase.id.GlobalObjects(); !slices.Equal(got, testCase.want) {
			t.Errorf("%s: GlobalObjects() = %q, want %q", testCase.id, got, testCase.want)
		}
	}
}
