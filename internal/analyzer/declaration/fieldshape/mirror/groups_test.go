package mirror

import (
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

func stamped(name, file string, line int, extra string) Member {
	fields := []Field{
		{Flat: "id", Label: "ID", Ident: "int"},
		{Flat: "createdat", Label: "CreatedAt", Ident: "time"},
		{Flat: "updatedat", Label: "UpdatedAt", Ident: "time"},
		{Flat: extra, Label: extra, Ident: "string"},
	}
	return Member{
		Module: "m", Path: file, Name: name, Line: line, Language: language.Go,
		Fields: fields,
	}
}

func TestJudge_StampHits(t *testing.T) {
	t.Parallel()

	settings := allOn()
	settings.BookkeepingGroups, settings.MinBookkeeping = true, 3
	settings.Bookkeeping = []string{"createdat", "updatedat"}
	members := func() []Member {
		return []Member{
			stamped("Gamma", "c.go", 5, "g"), stamped("Alpha", "a.go", 3, "a"),
			stamped("Beta", "b.go", 9, "b"),
		}
	}
	testCases := []struct {
		name    string
		members []Member
		changed map[string]bool
		want    []Hit
	}{
		{
			"three shapes",
			members(),
			map[string]bool{"a.go": true, "b.go": true},
			[]Hit{
				{
					Path:    "a.go",
					Line:    3,
					Message: "CreatedAt, UpdatedAt repeat in 3 shapes: Alpha (a.go:3), Beta (b.go:9), Gamma (c.go:5)",
					Advice:  StampAdvice(language.Go),
				},
			},
		},
		{"nothing changed", members(), map[string]bool{"z.go": true}, nil},
		{"too few shapes", members()[:2], map[string]bool{"a.go": true}, nil},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := NewJudge(settings, nil, 3).StampHits(testCase.members, testCase.changed)
			if len(got) != len(testCase.want) || (len(got) > 0 && got[0] != testCase.want[0]) {
				t.Fatalf("hits = %+v, want %+v", got, testCase.want)
			}
		})
	}
}
