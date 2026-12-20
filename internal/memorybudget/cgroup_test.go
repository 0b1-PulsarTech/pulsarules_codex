package memorybudget

import (
	"testing"
	"testing/fstest"
)

func TestProcessCgroup(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name      string
		files     fstest.MapFS
		want      string
		wantFound bool
		wantErr   bool
	}{
		{
			name:      "v2 path",
			files:     fstest.MapFS{"cg": {Data: []byte("0::/a/b\n")}},
			want:      "a/b",
			wantFound: true,
		},
		{name: "v1 only", files: fstest.MapFS{"cg": {Data: []byte("4:memory:/a\n")}}},
		{name: "missing file", files: fstest.MapFS{}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got, found, err := processCgroup(testCase.files, "cg")
			if (err != nil) != testCase.wantErr || found != testCase.wantFound ||
				got != testCase.want {
				t.Fatalf("got = %q, %v, %v; want %q, %v, err %v",
					got, found, err, testCase.want, testCase.wantFound, testCase.wantErr)
			}
		})
	}
}

func TestCgroupLimit(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name      string
		files     fstest.MapFS
		path      string
		want      uint64
		wantFound bool
		wantErr   bool
	}{
		{name: "no files", files: fstest.MapFS{}, path: "a/b"},
		{
			name:    "unparsable limit",
			files:   fstest.MapFS{"root/a/memory.max": {Data: []byte("lots\n")}},
			path:    "a",
			wantErr: true,
		},
		{name: "invalid path is no ceiling", files: fstest.MapFS{}, path: "../x"},
		{
			name: "lowest of several levels",
			files: fstest.MapFS{
				"root/a/b/memory.max": {Data: []byte("50\n")},
				"root/a/memory.max":   {Data: []byte("40\n")},
				"root/memory.max":     {Data: []byte("max\n")},
			},
			path:      "a/b",
			want:      40,
			wantFound: true,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got, found, err := cgroupLimit(testCase.files, "root", testCase.path)
			if (err != nil) != testCase.wantErr || found != testCase.wantFound ||
				got != testCase.want {
				t.Fatalf("got = %d, %v, %v; want %d, %v, err %v",
					got, found, err, testCase.want, testCase.wantFound, testCase.wantErr)
			}
		})
	}
}
