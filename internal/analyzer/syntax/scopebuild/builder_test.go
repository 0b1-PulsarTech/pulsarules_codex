package scopebuild

import (
	"reflect"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func TestBuilderEmptyFrame(t *testing.T) {
	t.Parallel()

	var builder Builder
	builder.Enter(1)
	builder.Leave()
	if got := builder.Scopes(); len(got) != 0 {
		t.Fatalf("Scopes = %+v, want none", got)
	}
}

func TestBuilder(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		run  func(builder *Builder)
		want []syntax.Scope
	}{
		{
			name: "the parent is the nearest emitted frame",
			run: func(builder *Builder) {
				builder.Enter(1)
				builder.Declare("total", 1)
				builder.Enter(2)
				builder.Enter(3)
				builder.Declare("item", 3)
				builder.Leave()
				builder.Leave()
				builder.Leave()
			},
			want: []syntax.Scope{
				{ID: 1, Line: 1, Names: []syntax.ScopeName{{Name: "total", Line: 1, Seq: 1}}},
				{
					ID: 2, Parent: 1, Line: 3,
					Names: []syntax.ScopeName{{Name: "item", Line: 3, Seq: 2}},
				},
			},
		},
		{
			name: "a blind frame hides its names and is skipped as a parent",
			run: func(builder *Builder) {
				builder.Enter(1)
				builder.Declare("count", 1)
				builder.EnterBlind()
				builder.Declare("attr", 2)
				builder.Enter(3)
				builder.Declare("self", 3)
				builder.Leave()
				builder.Leave()
				builder.Leave()
			},
			want: []syntax.Scope{
				{ID: 1, Line: 1, Names: []syntax.ScopeName{{Name: "count", Line: 1, Seq: 1}}},
				{
					ID: 2, Parent: 1, Line: 3,
					Names: []syntax.ScopeName{{Name: "self", Line: 3, Seq: 2}},
				},
			},
		},
		{
			name: "a repeated or blank name is kept once or dropped",
			run: func(builder *Builder) {
				builder.Enter(1)
				builder.Declare("value", 1)
				builder.Declare("value", 2)
				builder.Declare("_", 3)
				builder.Declare("", 4)
				builder.Leave()
			},
			want: []syntax.Scope{
				{ID: 1, Line: 1, Names: []syntax.ScopeName{{Name: "value", Line: 1, Seq: 1}}},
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
