package filerole

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
)

func TestAnalyzeGoWording(t *testing.T) {
	t.Parallel()

	models := pass.ParamSet{"roles": []any{"models"}}
	testCases := []struct {
		name  string
		files map[string]string
		want  []string
	}{
		{
			name: "a struct names itself a struct",
			files: map[string]string{
				"svc/a.go": "package svc\n\ntype ListRequest struct{}\n",
				"svc/b.go": plainSource,
			},
			want: []string{"struct ListRequest is declared outside models.go"},
		},
		{
			name: "a non struct type is a type",
			files: map[string]string{
				"svc/a.go": "package svc\n\ntype ListRequest []int\n",
				"svc/b.go": plainSource,
			},
			want: []string{"type ListRequest is declared outside models.go"},
		},
		{
			name: "an alias and a local type are skipped",
			files: map[string]string{
				"svc/a.go": "package svc\n\ntype ListRequest = other.Request\n\n" +
					"func Run() { type GetRequest struct{} }\n",
				"svc/b.go": plainSource,
			},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			var got []string
			for _, hit := range analyze(t, testCase.files, "svc/a.go", models) {
				got = append(got, hit.Message)
			}
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("messages = %q, want %q", got, testCase.want)
			}
		})
	}
}
