package dartsyntax

import (
	"slices"
	"testing"
)

func TestWithPackages(t *testing.T) {
	t.Parallel()
	testCases := []struct {
		name  string
		files map[string]string
		path  string
		want  request
	}{
		{
			name:  "root pubspec",
			files: map[string]string{"pubspec.yaml": "name: acme_app\n"},
			path:  "lib/a.dart",
			want:  request{Path: "lib/a.dart", PkgName: "acme_app"},
		},
		{
			name: "nearest pubspec wins",
			files: map[string]string{
				"pubspec.yaml":               "name: acme_root\n",
				"packages/shop/pubspec.yaml": "name: acme_shop\n",
			},
			path: "packages/shop/lib/a.dart",
			want: request{
				Path:    "packages/shop/lib/a.dart",
				PkgName: "acme_shop",
				PkgDir:  "packages/shop",
			},
		},
		{
			name:  "no pubspec",
			files: map[string]string{},
			path:  "lib/a.dart",
			want:  request{Path: "lib/a.dart"},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			read := func(path string) ([]byte, bool) {
				content, isFound := testCase.files[path]
				return []byte(content), isFound
			}
			got := withPackages([]request{{Path: testCase.path}}, read)
			if !slices.Equal(got, []request{testCase.want}) {
				t.Errorf("withPackages = %+v, want %+v", got, testCase.want)
			}
		})
	}
}

func TestWithPackagesWithoutReader(t *testing.T) {
	t.Parallel()
	requests := []request{{Path: "lib/a.dart"}}
	if got := withPackages(requests, nil); !slices.Equal(got, requests) {
		t.Errorf("withPackages = %+v, want unchanged", got)
	}
}
