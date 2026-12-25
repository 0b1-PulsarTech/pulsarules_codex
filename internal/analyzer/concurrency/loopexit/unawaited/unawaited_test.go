package unawaited

import (
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

type modulesMock map[string]string

func (mock modulesMock) Resolve(_ string, _ language.ID, literal string) (string, bool) {
	target, isFound := mock[literal]
	return target, isFound
}

func asyncFunc(name string, line int) syntax.Function {
	return syntax.Function{
		Name: name, Line: line, BodyStart: line, BodyEnd: line, Async: true, TopLevel: true,
	}
}

func declared(kind syntax.NameKind, names ...string) []syntax.Name {
	out := make([]syntax.Name, 0, len(names))
	for _, name := range names {
		out = append(out, syntax.Name{Name: name, Kind: kind})
	}
	return out
}

func statement(name string) syntax.Call {
	return syntax.Call{Line: 9, Name: name, IsStatement: true}
}

func memberFunc(name, class string, isAsync bool) syntax.Function {
	return syntax.Function{
		Name: name, Class: class, Line: 8, BodyStart: 8, BodyEnd: 10, Async: isAsync,
	}
}

func TestProject_Unawaited(t *testing.T) {
	t.Parallel()

	local := syntax.File{
		Path: "a.ts", Language: language.TypeScript,
		Functions: []syntax.Function{asyncFunc("save", 1)},
		Names:     declared(syntax.NameFunction, "save"),
	}
	shadowed := local
	shadowed.Names = append(declared(syntax.NameParameter, "save"), local.Names...)
	synchronous := local
	synchronous.Functions = []syntax.Function{{Name: "save", Line: 1, TopLevel: true}}
	inClass := syntax.File{
		Path:     "a.py",
		Language: language.Python,
		Functions: []syntax.Function{
			memberFunc("save", "Repo", true),
			memberFunc("run", "Repo", false),
		},
	}
	self := syntax.Call{Line: 9, Name: "save", Receiver: "self", IsStatement: true}
	dartMethod := syntax.File{
		Path: "a.dart", Language: language.Dart,
		Functions: []syntax.Function{memberFunc("save", "Repo", true)},
		Classes:   []syntax.Class{{Name: "Repo"}},
		Names:     declared(syntax.NameMethod, "save"),
	}
	dartHeir := syntax.File{
		Path: "b.dart", Language: language.Dart,
		Imports:   []syntax.Import{{Literal: "'repo.dart'"}},
		Functions: []syntax.Function{memberFunc("run", "Child", false)},
		Classes:   []syntax.Class{{Name: "Child", Inherits: true}},
	}
	dartCaller := syntax.File{
		Path: "c.dart", Language: language.Dart, Imports: dartHeir.Imports,
	}
	dartTarget := &syntax.File{
		Path: "repo.dart", Language: language.Dart,
		Functions: []syntax.Function{asyncFunc("save", 1)},
		Names:     declared(syntax.NameFunction, "save"),
	}
	target := &syntax.File{
		Path: "repo.py", Language: language.Python,
		Functions: []syntax.Function{asyncFunc("save", 1)},
		Names:     declared(syntax.NameFunction, "save"),
	}
	caller := syntax.File{Path: "b.py", Language: language.Python}
	imported := syntax.Call{
		Line: 9, Name: "save", Package: "repo", Local: "save", IsStatement: true,
	}
	member := syntax.Call{
		Line:        9,
		Name:        "repo.save",
		Package:     "app",
		Local:       "repo",
		Receiver:    "repo",
		IsStatement: true,
	}
	object := syntax.File{Path: "c.ts", Language: language.TypeScript}

	testCases := []struct {
		name string
		file syntax.File
		call syntax.Call
		want bool
	}{
		{name: "a local async function", file: local, call: statement("save"), want: true},
		{name: "not a statement", file: local, call: syntax.Call{Line: 9, Name: "save"}},
		{name: "a shadowing parameter", file: shadowed, call: statement("save")},
		{name: "a synchronous function", file: synchronous, call: statement("save")},
		{name: "an unknown name", file: local, call: statement("load")},
		{
			name: "an unknown receiver", file: local,
			call: syntax.Call{Line: 9, Name: "save", Receiver: "repo", IsStatement: true},
		},
		{name: "a method through self", file: inClass, call: self, want: true},
		{
			name: "self outside a class", file: local,
			call: self,
		},
		{name: "a Dart method called bare", file: dartMethod, call: statement("save"), want: true},
		{name: "a Dart class that may inherit the name", file: dartHeir, call: statement("save")},
		{name: "a Dart import", file: dartCaller, call: statement("save"), want: true},
		{name: "a Python import", file: caller, call: imported, want: true},
		{
			name: "a Python submodule member", file: caller, call: member, want: true,
		},
		{
			name: "an object member in TypeScript", file: object, call: member,
		},
		{
			name: "an unresolved import", file: caller,
			call: syntax.Call{
				Line: 9, Name: "save", Package: "ext", Local: "save", IsStatement: true,
			},
		},
	}
	files := map[string]*syntax.File{target.Path: target, dartTarget.Path: dartTarget}
	modules := modulesMock{"repo": "repo.py", "app.repo": "repo.py", "'repo.dart'": "repo.dart"}
	project := NewProject(files, modules)
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := project.Unawaited(&testCase.file, testCase.call); got != testCase.want {
				t.Fatalf("unawaited = %v, want %v", got, testCase.want)
			}
		})
	}
}
