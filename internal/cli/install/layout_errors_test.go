package install

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/projectfile"
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

func TestProfileIDsErrorsForm(t *testing.T) {
	t.Parallel()

	idx := profileIndex("go-service", "errors-named")
	named := projectfile.ErrorsEntry{ResultForm: "named"}
	testCases := []struct {
		name   string
		layout string
		file   *projectfile.File
		idx    *knowledge.Index
		want   []string
	}{
		{
			name: "named form", file: &projectfile.File{Errors: named},
			idx: idx, want: []string{"errors-named"},
		},
		{
			name: "named form after the layout", layout: "go-service",
			file: &projectfile.File{Errors: named}, idx: idx,
			want: []string{"go-service", "errors-named"},
		},
		{
			name: "positional is the default",
			file: &projectfile.File{Errors: projectfile.ErrorsEntry{ResultForm: "positional"}},
			idx:  idx,
		},
		{name: "unset", file: &projectfile.File{}, idx: idx},
		{
			name: "named form without its profile",
			file: &projectfile.File{Errors: named}, idx: profileIndex("go-service"),
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := profileIDs(testCase.layout, testCase.file, testCase.idx)
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("profileIDs() = %v, want %v", got, testCase.want)
			}
		})
	}
}
