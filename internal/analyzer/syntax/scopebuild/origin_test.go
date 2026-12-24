package scopebuild

import (
	"reflect"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func TestBuilderOrigins(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		run  func(builder *Builder)
		want []syntax.Scope
	}{
		{
			name: "a signature name is marked",
			run: func(builder *Builder) {
				builder.Enter(1)
				builder.DeclareSignature("ctx", 1)
				builder.Leave()
			},
			want: []syntax.Scope{
				{ID: 1, Line: 1, Names: []syntax.ScopeName{
					{Name: "ctx", Line: 1, Seq: 1, Signature: true},
				}},
			},
		},
		{
			name: "a builtin shadow is marked",
			run: func(builder *Builder) {
				builder.Enter(1)
				builder.DeclareBuiltin("len", 2)
				builder.Leave()
			},
			want: []syntax.Scope{
				{ID: 1, Line: 1, Names: []syntax.ScopeName{
					{Name: "len", Line: 2, Seq: 1, Builtin: true},
				}},
			},
		},
		{
			name: "a self copy is marked",
			run: func(builder *Builder) {
				builder.Enter(1)
				builder.DeclareSelfCopy("num", 2)
				builder.Leave()
			},
			want: []syntax.Scope{
				{ID: 1, Line: 1, Names: []syntax.ScopeName{
					{Name: "num", Line: 2, Seq: 1, SelfCopy: true},
				}},
			},
		},
		{
			name: "redeclaring a signature name records one reuse",
			run: func(builder *Builder) {
				builder.Enter(1)
				builder.DeclareSignature("err", 1)
				builder.Declare("err", 3)
				builder.Declare("err", 4)
				builder.Declare("out", 4)
				builder.Declare("out", 5)
				builder.Leave()
			},
			want: []syntax.Scope{
				{
					ID: 1, Line: 1,
					Names: []syntax.ScopeName{
						{Name: "err", Line: 1, Seq: 1, Signature: true},
						{Name: "out", Line: 4, Seq: 2},
					},
					Reused: []syntax.ScopeName{{Name: "err", Line: 3, Seq: 1}},
				},
			},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			var builder Builder
			testCase.run(&builder)
			if got := builder.Scopes(); !reflect.DeepEqual(got, testCase.want) {
				t.Fatalf("Scopes = %+v, want %+v", got, testCase.want)
			}
		})
	}
}
