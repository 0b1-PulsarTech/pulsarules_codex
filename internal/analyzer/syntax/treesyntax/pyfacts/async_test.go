package pyfacts

import (
	"slices"
	"testing"
)

type asyncFact struct {
	Name, Class     string
	Async, TopLevel bool
}

func TestCollect_Async(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		lines []string
		want  []asyncFact
	}{
		{
			name:  "async def",
			lines: []string{"async def save():", "    pass"},
			want:  []asyncFact{{Name: "save", Async: true, TopLevel: true}},
		},
		{
			name:  "plain def",
			lines: []string{"def save():", "    pass"},
			want:  []asyncFact{{Name: "save", TopLevel: true}},
		},
		{
			name:  "async generator is not awaited",
			lines: []string{"async def save():", "    yield 1"},
			want:  []asyncFact{{Name: "save", TopLevel: true}},
		},
		{
			name:  "nested yield does not make the outer a generator",
			lines: []string{"async def save():", "    def inner():", "        yield 1"},
			want: []asyncFact{
				{Name: "save", Async: true, TopLevel: true},
				{Name: "inner"},
			},
		},
		{
			name:  "decorator that may change the return",
			lines: []string{"@shared_task", "async def save():", "    pass"},
			want:  []asyncFact{{Name: "save", TopLevel: true}},
		},
		{
			name: "preserving decorator on a method",
			lines: []string{
				"class Repo:", "    @staticmethod", "    async def save():", "        pass",
			},
			want: []asyncFact{{Name: "save", Class: "Repo", Async: true}},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			var got []asyncFact
			for _, fn := range collect(t, testCase.lines...).Functions {
				got = append(got, asyncFact{
					Name: fn.Name, Class: fn.Class, Async: fn.Async, TopLevel: fn.TopLevel,
				})
			}
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("functions = %+v, want %+v", got, testCase.want)
			}
		})
	}
}
