package calls

import (
	"slices"
	"testing"
)

type localFact struct {
	Name, Local string
	IsStatement bool
}

func TestCollect_Local(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		lines []string
		want  []localFact
	}{
		{
			name:  "bare statement",
			lines: []string{"save()"},
			want:  []localFact{{Name: "save", IsStatement: true}},
		},
		{
			name:  "renamed import keeps the local name",
			lines: []string{"from repo import save as keep", "keep()"},
			want:  []localFact{{Name: "save", Local: "keep", IsStatement: true}},
		},
		{
			name:  "module alias",
			lines: []string{"import app.repo as repo", "repo.save()"},
			want:  []localFact{{Name: "save", Local: "repo", IsStatement: true}},
		},
		{
			name:  "awaited",
			lines: []string{"async def run():", "    await save()"},
			want:  []localFact{{Name: "save"}},
		},
		{
			name:  "yielded",
			lines: []string{"def run():", "    yield save()"},
			want:  []localFact{{Name: "save"}},
		},
		{name: "stored", lines: []string{"one = save()"}, want: []localFact{{Name: "save"}}},
		{name: "listed", lines: []string{"all = [save()]"}, want: []localFact{{Name: "save"}}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			var got []localFact
			for _, call := range collect(t, testCase.lines...).Calls {
				got = append(got, localFact{
					Name: call.Name, Local: call.Local, IsStatement: call.IsStatement,
				})
			}
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("calls = %+v, want %+v", got, testCase.want)
			}
		})
	}
}
