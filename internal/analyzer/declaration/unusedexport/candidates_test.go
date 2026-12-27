package unusedexport

import (
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

func TestCandidatesIn_Scope(t *testing.T) {
	t.Parallel()

	typeName := syntax.Name{Name: "Thing", Kind: syntax.NameType, Line: 1, Exported: true}
	typeFile := &syntax.File{Names: []syntax.Name{typeName}}
	functionName := syntax.Name{Name: "Run", Kind: syntax.NameFunction, Line: 2, Exported: true}
	allowThing := pass.ParamSet{"allow": []any{"Thing"}}
	nested := &syntax.File{
		Language:  language.TypeScript,
		Names:     []syntax.Name{functionName},
		Functions: []syntax.Function{{Name: "Run", Kind: syntax.FuncFunction, Line: 2}},
	}
	testCases := []struct {
		name   string
		change pass.FileChange
		file   *syntax.File
		params pass.ParamSet
		want   int
	}{
		{"exported type", pass.FileChange{Path: "src/a.ts"}, typeFile, nil, 1},
		{"nested function", pass.FileChange{Path: "src/a.ts"}, nested, nil, 0},
		{
			"unexported and unjudged kinds",
			pass.FileChange{Path: "src/a.ts"},
			&syntax.File{Names: []syntax.Name{
				{Name: "hidden", Kind: syntax.NameType, Line: 1},
				{Name: "Limit", Kind: syntax.NameConstant, Line: 1, Exported: true},
				{Name: "Value", Kind: syntax.NameVariable, Line: 1, Exported: true},
				{Name: "Run", Kind: syntax.NameMethod, Line: 1, Exported: true},
			}},
			nil, 0,
		},
		{
			"implicit dictated and exempt names",
			pass.FileChange{Path: "src/a.ts"},
			&syntax.File{Names: []syntax.Name{
				{Name: "Thing", Kind: syntax.NameType, Line: 1, Exported: true, Implicit: true},
				{Name: "Other", Kind: syntax.NameType, Line: 1, Exported: true, Dictated: true},
				{Name: "Third", Kind: syntax.NameType, Line: 1, Exported: true, Exempt: true},
			}},
			nil, 0,
		},
		{"main and init", pass.FileChange{Path: "src/a.ts"}, mainAndInitFile(), nil, 0},
		{"test file", pass.FileChange{Path: "src/a.test.ts", IsTest: true}, typeFile, nil, 0},
		{"generated file", pass.FileChange{Path: "src/a.ts", Generated: true}, typeFile, nil, 0},
		{"declaration file", pass.FileChange{Path: "src/app.d.ts"}, typeFile, nil, 0},
		{"test support", pass.FileChange{Path: "web/testutil/a.ts"}, typeFile, nil, 0},
		{"allowed name", pass.FileChange{Path: "src/a.ts"}, typeFile, allowThing, 0},
		{
			"local Go type",
			pass.FileChange{Path: "internal/x/x.go"},
			&syntax.File{
				Language: language.Go,
				Names: []syntax.Name{{
					Name: "Thing", Kind: syntax.NameType, Line: 1, Exported: true, Local: true,
				}},
			},
			nil, 0,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			settings, problems := schema().Decode(testCase.params)
			if len(problems) != 0 {
				t.Fatalf("schema problems = %q", problems)
			}
			got := candidatesIn(testCase.change, testCase.file, settings)
			if len(got) != testCase.want {
				t.Fatalf("candidates = %+v, want %d", got, testCase.want)
			}
		})
	}
}

func mainAndInitFile() *syntax.File {
	return &syntax.File{
		Language: language.TypeScript,
		Names: []syntax.Name{
			{Name: "main", Kind: syntax.NameFunction, Line: 1, Exported: true},
			{Name: "init", Kind: syntax.NameFunction, Line: 2, Exported: true},
		},
		Functions: []syntax.Function{
			{Name: "main", Kind: syntax.FuncFunction, Line: 1, TopLevel: true},
			{Name: "init", Kind: syntax.FuncFunction, Line: 2, TopLevel: true},
		},
	}
}
