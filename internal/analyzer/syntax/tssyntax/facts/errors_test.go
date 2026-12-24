package facts

import (
	"reflect"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func TestErrorFacts(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name        string
		text        string
		wantThrows  []syntax.Throw
		wantCatches []syntax.Catch
		wantNulls   []syntax.NullResult
	}{
		{name: "clean file", text: "export const a = 1;\n"},
		{
			name:       "throw of a new error names its class",
			text:       "export function f() {\n\tthrow new Error('x');\n}\n",
			wantThrows: []syntax.Throw{{Line: 2, Kind: syntax.ThrowRaise, Type: "Error"}},
		},
		{
			name:       "throw of a plain value has no class",
			text:       "function f(err) {\n\tthrow err;\n}\n",
			wantThrows: []syntax.Throw{{Line: 2, Kind: syntax.ThrowRaise}},
		},
		{
			name:        "catch clause and promise catch",
			text:        "try {\n\tf();\n} catch (error) {\n\tg();\n}\nfetch('/x').catch(() => null);\n",
			wantCatches: []syntax.Catch{{Line: 3}, {Line: 6}},
		},
		{
			name: "framework calls throw, logs and other receivers do not",
			text: "error(404);\nconsole.error('logged');\nctx.error('x');\nthis.error('y');\n" +
				"redirect(303, '/x');\nconst error = 1;\n",
			wantThrows: []syntax.Throw{
				{Line: 1, Kind: syntax.ThrowFramework, Type: "error"},
				{Line: 4, Kind: syntax.ThrowFramework, Type: "this.error"},
				{Line: 5, Kind: syntax.ThrowFramework, Type: "redirect"},
			},
		},
		{
			name:      "an object with both fields null is an empty result",
			text:      "export const none = { value: null, error: null };\n",
			wantNulls: []syntax.NullResult{{Line: 1}},
		},
		{
			name: "an object with one non-null field is not",
			text: "const a = { value: 1, error: null };\nconst b = { error: null };\n" +
				"const c = { value: null, ...rest };\n",
		},
		{
			name: "computed keys never name a result field",
			text: "const a = { [k]: null };\nconst b = { ['value']: null, ['error']: null };\n",
		},
		{
			name:      "a computed key beside both fields keeps the empty result",
			text:      "const a = { [k]: null, value: null, error: null };\n",
			wantNulls: []syntax.NullResult{{Line: 1}},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			file := collectOf(t, testCase.text, Options{})
			if !reflect.DeepEqual(file.Throws, testCase.wantThrows) {
				t.Errorf("throws = %+v, want %+v", file.Throws, testCase.wantThrows)
			}
			if !reflect.DeepEqual(file.Catches, testCase.wantCatches) {
				t.Errorf("catches = %+v, want %+v", file.Catches, testCase.wantCatches)
			}
			if !reflect.DeepEqual(file.NullResults, testCase.wantNulls) {
				t.Errorf("null results = %+v, want %+v", file.NullResults, testCase.wantNulls)
			}
		})
	}
}
