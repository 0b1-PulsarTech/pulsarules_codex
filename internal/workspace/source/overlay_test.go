package source

import (
	"path/filepath"
	"testing"
	"testing/fstest"
)

func TestNewOverlayProvider(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	disk := fstest.MapFS{
		"pkg/a.go": {Data: []byte("disk a")},
		"pkg/b.go": {Data: []byte("disk b")},
	}
	provider := NewOverlayProvider(
		NewFSProvider(disk, root, SkipSet{}), root,
		map[string][]byte{"pkg/a.go": []byte("index a"), "gone.go": []byte("index gone")},
	)
	testCases := []struct {
		name   string
		path   string
		want   string
		wantOK bool
	}{
		{name: "overlaid path", path: "pkg/a.go", want: "index a", wantOK: true},
		{name: "unclean path", path: "./pkg/a.go", want: "index a", wantOK: true},
		{
			name: "absolute path", path: filepath.Join(root, "pkg", "a.go"),
			want: "index a", wantOK: true,
		},
		{name: "file missing from disk", path: "gone.go", want: "index gone", wantOK: true},
		{name: "other path reads disk", path: "pkg/b.go", want: "disk b", wantOK: true},
		{name: "unknown path", path: "pkg/c.go"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got, ok := provider.Read(testCase.path)
			if string(got) != testCase.want || ok != testCase.wantOK {
				t.Fatalf("Read = %q, %v; want %q, %v", got, ok, testCase.want, testCase.wantOK)
			}
		})
	}
}
