package nolint

import (
	"maps"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestDartOff(t *testing.T) {
	t.Parallel()

	const (
		off    = "linter:\n  rules:\n    avoid_print: false\n"
		ignore = "analyzer:\n  errors:\n    todo: ignore\n"
		config = `{"packages":[{"name":"team","rootUri":"../vendor/team","packageUri":"lib/"}]}`
	)
	testCases := []struct {
		name, options string
		files         map[string]string
		want          []string
	}{
		{"local rule off", off, nil, []string{"avoid_print"}},
		{"severity other than ignore", "analyzer:\n  errors:\n    todo: info\n", nil, nil},
		{"broken yaml", "linter: [", nil, nil},
		{
			"relative include",
			"include: ../base.yaml\n",
			map[string]string{"base.yaml": off},
			[]string{"avoid_print"},
		},
		{
			"include list and chain",
			"include:\n  - ../first.yaml\n  - ../second.yaml\n",
			map[string]string{
				"first.yaml": "include: third.yaml\n", "third.yaml": off, "second.yaml": ignore,
			},
			[]string{"avoid_print", "todo"},
		},
		{
			"local rule list turns an included rule back on",
			"include: ../base.yaml\nlinter:\n  rules:\n    - avoid_print\n",
			map[string]string{"base.yaml": off},
			nil,
		},
		{
			"local severity overrides an included ignore",
			"include: ../base.yaml\nanalyzer:\n  errors:\n    todo: error\n",
			map[string]string{"base.yaml": ignore},
			nil,
		},
		{
			"package include",
			"include: package:team/strict.yaml\n",
			map[string]string{
				".dart_tool/package_config.json": config, "vendor/team/lib/strict.yaml": off,
			},
			[]string{"avoid_print"},
		},
		{
			"unresolved include may turn earlier ones back on",
			"include:\n  - ../base.yaml\n  - package:absent/strict.yaml\n",
			map[string]string{"base.yaml": off},
			nil,
		},
		{
			"local off survives an unresolved include",
			"include: package:absent/strict.yaml\n" + off,
			nil,
			[]string{"avoid_print"},
		},
		{
			"include cycle",
			"include: ../base.yaml\n",
			map[string]string{"base.yaml": "include: pkg/analysis_options.yaml\n" + off},
			[]string{"avoid_print"},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			dir := t.TempDir()
			files := map[string]string{"pkg/analysis_options.yaml": testCase.options}
			maps.Copy(files, testCase.files)
			for name, content := range files {
				full := filepath.Join(dir, name)
				if err := os.MkdirAll(filepath.Dir(full), 0o750); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(full, []byte(content), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			var got []string
			names := dartOff(dir, "pkg/analysis_options.yaml", []byte(testCase.options))
			for name, isOff := range names {
				if isOff {
					got = append(got, name)
				}
			}
			slices.Sort(got)
			if !slices.Equal(got, testCase.want) {
				t.Errorf("dartOff() = %v, want %v", got, testCase.want)
			}
		})
	}
}
