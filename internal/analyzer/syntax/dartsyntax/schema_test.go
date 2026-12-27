package dartsyntax

import (
	"reflect"
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func TestDecodeFiles_CallFacts(t *testing.T) {
	t.Parallel()

	const raw = `{"lib/a.dart": {
	  "functions": [{"name": "run", "line": 3, "results": [{"name": "", "type": "int"}],
	    "rest": {"name": "args", "line": 3, "reads": [5]}, "test": true,
	    "fingerprint": "abc", "statements": 4}],
	  "signatures": [{"name": "run", "line": 3, "results": [{"type": "int"}]}],
	  "calls": [{"line": 6, "endLine": 7, "package": "io", "name": "exit",
	    "args": [{"text": "2", "int": 2, "hasInt": true, "str": "", "ident": ""}]}],
	  "refs": [{"line": 8, "package": "grpc", "name": "unknown"}],
	  "fields": [{"name": "clock", "line": 9, "type": "Clock"}]}}`
	files, err := decodeFiles([]byte(raw), []request{{Path: "lib/a.dart"}})
	if err != nil {
		t.Fatalf("decodeFiles error = %v", err)
	}
	file := files["lib/a.dart"]
	wantFn := syntax.Function{
		Name:        "run",
		Line:        3,
		Results:     []syntax.Result{{Type: "int"}},
		Rest:        syntax.Rest{Name: "args", Line: 3, Reads: []int{5}},
		Test:        true,
		Fingerprint: "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad",
		Statements:  4,
	}
	if !reflect.DeepEqual(file.Functions[0], wantFn) {
		t.Errorf("function = %+v, want %+v", file.Functions[0], wantFn)
	}
	wantCall := syntax.Call{
		Line: 6, EndLine: 7, Package: "io", Name: "exit",
		Args: []syntax.Arg{{Text: "2", Int: 2, HasInt: true}},
	}
	if !reflect.DeepEqual(file.Calls, []syntax.Call{wantCall}) {
		t.Errorf("calls = %+v, want %+v", file.Calls, wantCall)
	}
	if file.Refs[0] != (syntax.Ref{Line: 8, Package: "grpc", Name: "unknown"}) ||
		file.Fields[0] != (syntax.Field{Name: "clock", Line: 9, Type: "Clock"}) ||
		file.Signatures[0].Name != "run" {
		t.Errorf("refs/fields/signatures = %+v %+v %+v", file.Refs, file.Fields, file.Signatures)
	}
}

func TestDecodeFiles_AnalyzerFacts(t *testing.T) {
	t.Parallel()

	const raw = `{"lib/a.dart": {
	  "functions": [{"name": "run", "line": 3, "firstStatement": 5, "example": true}],
	  "names": [{"name": "manager", "kind": "variable", "line": 4, "typeDerived": true,
	    "implicit": true}],
	  "calls": [{"line": 6, "endLine": 6, "name": "info", "receiver": "logger",
	    "assign": "out", "args": [{"text": "pw", "idents": ["pw", "token"], "hasStr": true,
	      "inner": [{"line": 6, "endLine": 6, "name": "string"}]}]}],
	  "refs": [{"line": 8, "package": "codes", "name": "Unknown", "produced": true}]}}`
	files, err := decodeFiles([]byte(raw), []request{{Path: "lib/a.dart"}})
	if err != nil {
		t.Fatalf("decodeFiles error = %v", err)
	}
	file := files["lib/a.dart"]
	if fn := file.Functions[0]; fn.FirstStatement != 5 || !fn.Example {
		t.Errorf("function = %+v, want FirstStatement 5 and Example", fn)
	}
	if !file.Names[0].TypeDerived || !file.Names[0].Implicit {
		t.Errorf("name = %+v, want TypeDerived and Implicit", file.Names[0])
	}
	call := file.Calls[0]
	arg := call.Args[0]
	if call.Receiver != "logger" || call.Assign != "out" || !arg.HasStr ||
		!slices.Equal(arg.Idents, []string{"pw", "token"}) || len(arg.Inner) != 1 {
		t.Errorf("call = %+v, want receiver, assign, idents, hasStr and inner", call)
	}
	if !file.Refs[0].Produced {
		t.Errorf("ref = %+v, want Produced", file.Refs[0])
	}
}
