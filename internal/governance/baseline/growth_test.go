package baseline

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
)

func sized(file string, lines int, severity finding.Severity) finding.Finding {
	return finding.Finding{
		AnalyzerID: "file-size", File: file, Severity: severity, Message: "file is too long",
		Size: finding.Size{Of: "lines", Value: lines},
	}
}

func packed(file string, count int, severity finding.Severity) finding.Finding {
	return finding.Finding{
		AnalyzerID: "package-file-count", File: file, Severity: severity, Message: "too many",
		Size: finding.Size{Of: "files", In: "pkg", Value: count},
	}
}

func withMessage(hit finding.Finding, message string) finding.Finding {
	hit.Message = message
	return hit
}

func TestSince_SizePairing(t *testing.T) {
	t.Parallel()

	heavy := func(file string, line, weight int) finding.Finding {
		return finding.Finding{
			AnalyzerID: "nested-if",
			File:       file,
			Line:       line,
			Severity:   finding.SeverityWarning,
			Message:    "nested if",
			Size:       finding.Size{Of: "nested if in run", Value: weight, IsAdvisory: true},
		}
	}
	oldSource := fakeSource{"a.go": {"if first {", "if second {"}}
	newSource := fakeSource{"a.go": {"if added {", "if first {", "if second {"}}
	moved := map[string]string{
		"pkg/a.go": "moved/a.go", "pkg/b.go": "moved/b.go", "pkg/c.go": "other/c.go",
		"pkg/a.md": "other/a.md", "pkg/a_test.go": "other/a_test.go",
		"web/a.ts": "ui/a.ts", "web/b.svelte": "ui/b.svelte", "web/c.svelte": "ui/c.svelte",
		"lib/a.test.ts": "tests/a.test.ts", "lib/b.test.ts": "tests/b.test.ts",
	}
	inMoved := func(file, dir string, count int) finding.Finding {
		hit := packed(file, count, finding.SeverityWarning)
		hit.Size.In = dir
		return hit
	}
	crossed := inMoved("other/c.go", "other", 3)
	crossed.Severity = finding.SeverityError
	added := heavy("a.go", 1, 8)
	testCases := []struct {
		name    string
		past    []finding.Finding
		renames map[string]string
		hits    []finding.Finding
		want    []finding.Finding
	}{
		{
			name: "the added one is reported, not the ones on unchanged lines",
			past: []finding.Finding{heavy("a.go", 1, 6), heavy("a.go", 2, 9)},
			hits: []finding.Finding{added, heavy("a.go", 2, 6), heavy("a.go", 3, 9)},
			want: []finding.Finding{added},
		},
		{
			name: "growth is measured against the same line",
			past: []finding.Finding{heavy("a.go", 1, 6), heavy("a.go", 2, 60)},
			hits: []finding.Finding{heavy("a.go", 2, 54), heavy("a.go", 3, 60)},
			want: []finding.Finding{
				withMessage(heavy("a.go", 2, 54), "nested if; it was 6 at the merge base"),
			},
		},
		{
			name:    "a renamed directory keeps its size",
			renames: moved,
			past:    []finding.Finding{inMoved("pkg/a.go", "pkg", 3)},
			hits:    []finding.Finding{inMoved("moved/b.go", "moved", 3)},
		},
		{
			name:    "a renamed directory of mixed languages keeps its size",
			renames: moved,
			past:    []finding.Finding{inMoved("web/a.ts", "web", 3)},
			hits:    []finding.Finding{inMoved("ui/a.ts", "ui", 3)},
		},
		{
			name:    "a directory that lost only its tests is still the same one",
			renames: moved,
			past:    []finding.Finding{inMoved("lib/a.ts", "lib", 3)},
			hits:    []finding.Finding{inMoved("lib/a.ts", "lib", 3)},
		},
		{
			name:    "a directory that took a few files is not the renamed one",
			renames: moved,
			past:    []finding.Finding{inMoved("pkg/a.go", "pkg", 3)},
			hits:    []finding.Finding{inMoved("other/c.go", "other", 3)},
			want:    []finding.Finding{crossed},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			past := Past{
				Hits: testCase.past, Source: oldSource, Renames: testCase.renames,
			}
			got := Since(past, Side{Hits: testCase.hits, Source: newSource})
			if !slices.Equal(got, testCase.want) {
				t.Errorf("Since() = %+v, want %+v", got, testCase.want)
			}
		})
	}
}

func TestSince_Size(t *testing.T) {
	t.Parallel()

	const grewFrom200 = "file is too long; it was 200 at the merge base"
	testCases := []struct {
		name    string
		past    []finding.Finding
		renames map[string]string
		hit     finding.Finding
		want    []finding.Finding
	}{
		{
			name: "crossing the limit is an error",
			hit:  sized("a.go", 190, finding.SeverityWarning),
			want: []finding.Finding{sized("a.go", 190, finding.SeverityError)},
		},
		{
			name: "a check lowered to info stays info",
			hit:  sized("a.go", 190, finding.SeverityInfo),
			want: []finding.Finding{sized("a.go", 190, finding.SeverityInfo)},
		},
		{
			name: "growing past an old excess is a warning",
			past: []finding.Finding{sized("a.go", 200, finding.SeverityWarning)},
			hit:  sized("a.go", 210, finding.SeverityWarning),
			want: []finding.Finding{
				withMessage(sized("a.go", 210, finding.SeverityWarning), grewFrom200),
			},
		},
		{
			name: "growing above the hard cap it was already over is a warning",
			past: []finding.Finding{sized("a.go", 200, finding.SeverityError)},
			hit:  sized("a.go", 210, finding.SeverityError),
			want: []finding.Finding{
				withMessage(sized("a.go", 210, finding.SeverityWarning), grewFrom200),
			},
		},
		{
			name: "crossing the hard cap is an error",
			past: []finding.Finding{sized("a.go", 200, finding.SeverityWarning)},
			hit:  sized("a.go", 400, finding.SeverityError),
			want: []finding.Finding{
				withMessage(sized("a.go", 400, finding.SeverityError), grewFrom200),
			},
		},
		{
			name: "shrinking under the hard cap is silent",
			past: []finding.Finding{sized("a.go", 400, finding.SeverityError)},
			hit:  sized("a.go", 200, finding.SeverityWarning),
		},
		{
			name:    "a renamed file that did not grow is silent",
			renames: map[string]string{"a.go": "b.go"},
			past:    []finding.Finding{sized("a.go", 200, finding.SeverityWarning)},
			hit:     sized("b.go", 200, finding.SeverityWarning),
		},
		{
			name: "a directory is the same one whatever file names it",
			past: []finding.Finding{packed("pkg/a.go", 12, finding.SeverityWarning)},
			hit:  packed("pkg/b.go", 12, finding.SeverityWarning),
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			past := Past{
				Hits: testCase.past, Source: fakeSource{}, Renames: testCase.renames,
			}
			got := Since(past, Side{Hits: []finding.Finding{testCase.hit}, Source: fakeSource{}})
			if !slices.Equal(got, testCase.want) {
				t.Errorf("Since() = %+v, want %+v", got, testCase.want)
			}
		})
	}
}
