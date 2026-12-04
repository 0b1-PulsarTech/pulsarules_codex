package derived

import (
	"slices"
	"testing"
)

func TestResolve(t *testing.T) {
	t.Parallel()

	link := Link{Sources: []string{"a.go"}, Outputs: []string{"a.gen"}}
	selfOutput := Link{Sources: []string{"a.go"}, Outputs: []string{"a.gen", "a.go"}}
	testCases := []struct {
		name        string
		files       []string
		links       []Link
		wantSources []string
		wantOutputs []string
	}{
		{
			name:        "a file that is a source is never an output",
			files:       []string{"a.go", "a.gen"},
			links:       []Link{selfOutput},
			wantSources: []string{"a.go"},
			wantOutputs: []string{"a.gen"},
		},
		{
			name:        "both present",
			files:       []string{"a.go", "a.gen"},
			wantSources: []string{"a.go"},
			wantOutputs: []string{"a.gen"},
		},
		{name: "source alone", files: []string{"a.go"}},
		{name: "output alone", files: []string{"a.gen"}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			links := testCase.links
			if links == nil {
				links = []Link{link}
			}
			got := Resolve(testCase.files, links)
			if len(got.Sources) != len(testCase.wantSources) ||
				len(got.Outputs) != len(testCase.wantOutputs) {
				t.Fatalf("Resolve() = %+v", got)
			}
			for _, want := range testCase.wantSources {
				if !got.Sources[want] {
					t.Fatalf("Resolve() = %+v, want source %q", got, want)
				}
			}
		})
	}
}

func TestMigrations(t *testing.T) {
	t.Parallel()

	files := []string{"db/m/0001_a.sql", "db/m/0002_b.sql", "db/m/atlas.sum", "x/0003.sql", "a.go"}
	got := Migrations(files)
	want := []Link{
		{
			Sources: []string{"db/m/0001_a.sql", "db/m/0002_b.sql"},
			Outputs: []string{"db/m/atlas.sum"},
		},
		{Sources: []string{"x/0003.sql"}, Outputs: []string{"x/atlas.sum"}},
	}
	if len(got) != len(want) {
		t.Fatalf("Migrations() = %+v", got)
	}
	for idx := range want {
		if !slices.Equal(got[idx].Sources, want[idx].Sources) ||
			!slices.Equal(got[idx].Outputs, want[idx].Outputs) {
			t.Fatalf("Migrations()[%d] = %+v, want %+v", idx, got[idx], want[idx])
		}
	}
	resolved := Resolve(files, got)
	if len(resolved.Outputs) != 1 || !resolved.Outputs["db/m/atlas.sum"] ||
		len(resolved.Sources) != 2 {
		t.Fatalf("Resolve(Migrations()) = %+v", resolved)
	}
}
