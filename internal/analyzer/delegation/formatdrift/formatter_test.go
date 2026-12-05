package formatdrift

import (
	"slices"
	"testing"
)

func TestFormatters_Rows(t *testing.T) {
	t.Parallel()

	wantNames := []string{"gofumpt", "gofmt", "goimports", "golines", "dart", "ruff", "biome"}
	if got := formatterNames(); !slices.Equal(got, wantNames) {
		t.Fatalf("names %v, want %v", got, wantNames)
	}
	for _, row := range formatters() {
		t.Run(row.name, func(t *testing.T) {
			t.Parallel()

			if len(row.extensions) == 0 {
				t.Errorf("%s has no extensions", row.name)
			}
			argv := row.argv(100)
			if len(argv) == 0 || argv[0] != row.name {
				t.Errorf("%s argv %v does not start with its name", row.name, argv)
			}
			if row.needsConfig && row.findConfig == nil {
				t.Errorf("%s needs a config but has no finder", row.name)
			}
		})
	}
}

func TestFormatters_Auto(t *testing.T) {
	t.Parallel()

	var auto []string
	for _, row := range formatters() {
		if row.isAuto {
			auto = append(auto, row.name)
		}
	}
	if want := []string{"biome"}; !slices.Equal(auto, want) {
		t.Fatalf("auto formatters %v, want %v", auto, want)
	}
}

func TestFormatters_Extensions(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		want string
		ext  string
	}{
		{name: "go", ext: ".go", want: "gofumpt"},
		{name: "dart", ext: ".dart", want: "dart"},
		{name: "python", ext: ".py", want: "ruff"},
		{name: "svelte", ext: ".svelte", want: "biome"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			row, isFound := forExtension(testCase.ext)
			if !isFound || row.name != testCase.want {
				t.Fatalf("%s gave %q %v, want %q", testCase.ext, row.name, isFound, testCase.want)
			}
		})
	}
	if _, isFound := forExtension(".md"); isFound {
		t.Fatal(".md has a formatter")
	}
}
