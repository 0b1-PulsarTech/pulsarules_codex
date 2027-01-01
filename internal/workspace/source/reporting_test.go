package source

import (
	"path/filepath"
	"slices"
	"testing"
	"testing/fstest"
)

func TestNewReportingProvider(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	disk := fstest.MapFS{"pkg/a.go": {Data: []byte("a")}}
	testCases := []struct {
		name string
		path string
		want []string
	}{
		{name: "a file that is read says nothing", path: "pkg/a.go"},
		{name: "a miss is heard", path: "pkg/b.go", want: []string{"pkg/b.go"}},
		{
			name: "an absolute miss is heard by its relative path",
			path: filepath.Join(root, "pkg", "b.go"), want: []string{"pkg/b.go"},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			var got []string
			provider := NewReportingProvider(
				NewFSProvider(disk, root, SkipSet{}), root,
				func(rel string) { got = append(got, rel) },
			)
			provider.Read(testCase.path)
			if !slices.Equal(got, testCase.want) {
				t.Errorf("missed = %q, want %q", got, testCase.want)
			}
		})
	}
}
