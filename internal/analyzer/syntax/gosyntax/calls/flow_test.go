package calls

import (
	"go/ast"
	"reflect"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax/astcache"
)

func TestFlowOfStatements(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		body string
		want flow
	}{
		{"return", "return", flow{}},
		{"panic", "panic(\"boom\")", flow{}},
		{"goto", "goto done", flow{}},
		{"break", "break", flow{breaks: []string{""}}},
		{"labelled break", "break outer", flow{breaks: []string{"outer"}}},
		{"continue", "continue", flow{continues: []string{""}}},
		{"labelled continue", "continue outer", flow{continues: []string{"outer"}}},
		{"fallthrough", "fallthrough", flow{falls: true}},
		{"block", "{ break }", flow{breaks: []string{""}}},
		{"block stops at jump", "{ continue; return }", flow{continues: []string{""}}},
		{"labelled block break", "inner: { break inner }", flow{falls: true}},
		{"labelled if break", "inner: if ok { break inner } else { return }", flow{falls: true}},
		{"if without else falls", "if ok { return }", flow{falls: true}},
		{"if both leave", "if ok { return } else { panic(\"boom\") }", flow{}},
		{
			"if branches union",
			"if ok { break } else { continue }",
			flow{breaks: []string{""}, continues: []string{""}},
		},
		{"switch without default falls", "switch { case ok: return }", flow{falls: true}},
		{"switch default all leave", "switch { case ok: return; default: return }", flow{}},
		{
			"switch unlabelled break falls",
			"switch { case ok: break; default: return }",
			flow{falls: true},
		},
		{
			"switch own label break falls",
			"inner: switch { case ok: break inner; default: return }",
			flow{falls: true},
		},
		{
			"switch labelled jump goes out",
			"switch { case ok: break outer; default: return }",
			flow{breaks: []string{"outer"}},
		},
		{
			"type switch without default falls",
			"switch value.(type) { case int: return }",
			flow{falls: true},
		},
		{
			"type switch default all leave",
			"switch value.(type) { case int: return; default: return }",
			flow{},
		},
		{"select without default leaves", "select { case <-xs: return }", flow{}},
		{"select clause falls", "select { case <-xs: }", flow{falls: true}},
		{"select default all leave", "select { case <-xs: return; default: return }", flow{}},
		{
			"select unlabelled break falls",
			"select { case <-xs: break; default: return }",
			flow{falls: true},
		},
		{
			"select own label break falls",
			"inner: select { case <-xs: break inner; default: return }",
			flow{falls: true},
		},
		{"range loop falls", "for range xs { return }", flow{falls: true}},
		{"conditional loop falls", "for ok { return }", flow{falls: true}},
		{"infinite loop stays", "for {}", flow{}},
		{"infinite loop continue stays", "for { continue }", flow{}},
		{"infinite loop with break falls", "for { break }", flow{falls: true}},
		{
			"infinite loop labelled jump goes out",
			"for { break outer }",
			flow{breaks: []string{"outer"}},
		},
		{"infinite loop branch break falls", "for { if ok { break } }", flow{falls: true}},
		{"infinite loop own label continue stays", "inner: for { continue inner }", flow{}},
		{"infinite loop own label break falls", "inner: for { break inner }", flow{falls: true}},
		{"range loop consumes continue", "for range xs { continue }", flow{falls: true}},
		{"range loop consumes break", "for range xs { break }", flow{falls: true}},
		{
			"nested loop labelled jump goes out",
			"for range xs { for range ys { break outer } }",
			flow{falls: true, breaks: []string{"outer"}},
		},
		{
			"nested loop consumes own continue",
			"outer: for range xs { for range ys { continue outer } }",
			flow{falls: true},
		},
		{"infinite outer ignores inner break", "for { for { break } }", flow{}},
		{"defer func literal not entered", "defer func() { return }()", flow{falls: true}},
		{"other statement falls", "x()", flow{falls: true}},
		{"return stops later statements", "return; break", flow{}},
		{"jumps before return are kept", "if ok { break }; return", flow{breaks: []string{""}}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			body := parseFlowBody(t, testCase.body)
			if got := flowOfList(body); !reflect.DeepEqual(got, testCase.want) {
				t.Fatalf("flow = %+v, want %+v", got, testCase.want)
			}
		})
	}
}

func parseFlowBody(t *testing.T, body string) []ast.Stmt {
	t.Helper()

	cache := astcache.New()
	source := "package p\n\nfunc run() {\n" + body + "\n}\n"
	file, err := cache.Parse("p.go", []byte(source))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	decl, ok := file.Decls[0].(*ast.FuncDecl)
	if !ok {
		t.Fatalf("first declaration is %T, want function", file.Decls[0])
	}
	return decl.Body.List
}
