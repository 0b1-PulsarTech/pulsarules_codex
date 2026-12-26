package pyfacts

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func TestCollect_TypeText(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name        string
		def         string
		wantReturns string
		wantParams  []syntax.ParamType
	}{
		{
			"annotated", "def load(key: str, extra: dict[str, Any] = None) -> dict[str, Any]:",
			"dict[str, Any]",
			[]syntax.ParamType{
				{Name: "key", Type: "str"},
				{Name: "extra", Type: "dict[str, Any]", Optional: true},
			},
		},
		{
			"bare names and defaults", "def load(key, limit=3):", "",
			[]syntax.ParamType{{Name: "key"}, {Name: "limit", Optional: true}},
		},
		{
			"star arguments and markers", "def load(*rows: int, limit: int, **extra: Any):", "",
			[]syntax.ParamType{
				{Name: "*rows", Type: "int"},
				{Name: "limit", Type: "int"},
				{Name: "**extra", Type: "Any"},
			},
		},
		{
			"keyword marker is no parameter", "def load(*, limit: int):", "",
			[]syntax.ParamType{{Name: "limit", Type: "int"}},
		},
		{"no parameters", "def load() -> None:", "None", nil},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			file := collect(t, testCase.def, "    return 1")
			if len(file.Functions) != 1 {
				t.Fatalf("functions = %d, want 1", len(file.Functions))
			}
			got := file.Functions[0]
			if got.Returns != testCase.wantReturns {
				t.Errorf("Returns = %q, want %q", got.Returns, testCase.wantReturns)
			}
			if !slices.Equal(got.ParamTypes, testCase.wantParams) {
				t.Errorf("ParamTypes = %+v, want %+v", got.ParamTypes, testCase.wantParams)
			}
		})
	}
}
