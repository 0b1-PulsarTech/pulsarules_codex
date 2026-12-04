package dartsyntax

import (
	"slices"
	"testing"
)

func TestSummarizeDeclarationCtor(t *testing.T) {
	t.Parallel()
	const source = `final ErrGone = NotFoundError('gone');
final ErrPrefixed = errs.TimeoutException('x');
final ErrNew = new Exception('y');
final ErrCalled = makeError('z');
const ErrText = 'plain';
final ErrList = <int>[1];
`
	file := summarizeInline(t, map[string]string{"lib/a.dart": source})["lib/a.dart"]
	got := make([]string, 0, len(file.Declarations))
	for _, decl := range file.Declarations {
		got = append(got, decl.Name+"="+decl.Ctor)
	}
	want := []string{
		"ErrGone=NotFoundError", "ErrPrefixed=TimeoutException", "ErrNew=Exception",
		"ErrCalled=makeError", "ErrText=", "ErrList=",
	}
	if !slices.Equal(got, want) {
		t.Fatalf("ctors %q, want %q", got, want)
	}
}
