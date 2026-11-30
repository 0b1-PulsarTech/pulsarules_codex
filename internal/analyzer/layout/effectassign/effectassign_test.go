package effectassign

import (
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/source"
)

func newContext(name, text string) *pass.Context {
	system := fstest.MapFS{name: &fstest.MapFile{Data: []byte(text)}}
	ext := ".svelte"
	if name == "notes.md" {
		ext = ".md"
	}
	return &pass.Context{
		ChangedFiles: []pass.FileChange{{Path: name, Extension: ext}},
		Sources:      source.NewFSProvider(system, "", source.SkipSet{}),
		Config: &pass.AnalysisConfig{
			Analyzers: map[string]pass.AnalyzerConfig{ID: {Enabled: true}},
		},
	}
}

func script(body string) string { return "<script lang=\"ts\">\n" + body + "\n</script>\n<p />" }

type analyzeCase struct {
	name      string
	file      string
	text      string
	wantLines []int
}

func analyzeCases() []analyzeCase {
	return []analyzeCase{
		{
			name:      "one assignment",
			file:      "a.svelte",
			text:      script("let b = $state(1);\n$effect(() => {\n  a = b + 1;\n});"),
			wantLines: []int{3},
		},
		{
			name:      "several statements",
			file:      "a.svelte",
			text:      script("$effect(() => {\n  a = b\n  c ??= f; d ||= e\n})"),
			wantLines: []int{2},
		},
		{
			name:      "grouping parens and members read",
			file:      "a.svelte",
			text:      script("$effect(() => { total = (a + b) * items.length })"),
			wantLines: []int{2},
		},
		{
			name:      "reads a prop through a member",
			file:      "a.svelte",
			text:      script("$effect(() => { label = props.name })"),
			wantLines: []int{2},
		},
		{
			name: "two effects",
			file: "a.svelte",
			text: script(
				"$effect(() => { a = b })\n$effect(() => { c = f(d) })\n$effect(() => { e = g })",
			),
			wantLines: []int{2, 4},
		},
	}
}

func ignoredCases() []analyzeCase {
	return []analyzeCase{
		{
			name: "a call in the body",
			file: "a.svelte",
			text: script("$effect(() => { console.log(a) })"),
		},
		{
			name: "a call on the right",
			file: "a.svelte",
			text: script("$effect(() => { a = format(b) })"),
		},
		{
			name: "a cleanup return",
			file: "a.svelte",
			text: script("$effect(() => {\n  a = b\n  return () => {}\n})"),
		},
		{
			name: "a timer",
			file: "a.svelte",
			text: script("$effect(() => { timer = setInterval(tick, 1) })"),
		},
		{
			name: "a dom member target",
			file: "a.svelte",
			text: script("$effect(() => { el.scrollTop = top })"),
		},
		{
			name: "a document target",
			file: "a.svelte",
			text: script("$effect(() => { document.title = title })"),
		},
		{
			name: "an index target",
			file: "a.svelte",
			text: script("$effect(() => { cache[key] = value })"),
		},
		{name: "an empty body", file: "a.svelte", text: script("$effect(() => {})")},
		{name: "a conditional", file: "a.svelte", text: script("$effect(() => { if (a) b = 1 })")},
		{name: "an await", file: "a.svelte", text: script("$effect(() => { a = await b })")},
		{
			name: "a function on the right",
			file: "a.svelte",
			text: script("$effect(() => { handler = () => 1 })"),
		},
		{name: "a declaration", file: "a.svelte", text: script("$effect(() => { const a = b })")},
		{name: "a comparison", file: "a.svelte", text: script("$effect(() => { a === b })")},
		{
			name: "a comment in the body",
			file: "a.svelte",
			text: script("$effect(() => {\n  // note }\n  a = b\n})"),
		},
		{name: "an expression arrow", file: "a.svelte", text: script("$effect(() => (a = b))")},
		{name: "a pre effect", file: "a.svelte", text: script("$effect.pre(() => { a = b })")},
		{
			name: "a longer name",
			file: "a.svelte",
			text: script("$effectual(() => { a = b }); my$effect(() => { a = b })"),
		},
		{name: "an unclosed body", file: "a.svelte", text: script("$effect(() => { a = b")},
		{name: "a line comment", file: "a.svelte", text: script("// $effect(() => { a = b })")},
		{name: "a string", file: "a.svelte", text: script("const s = '$effect(() => { a = b })'")},
		{
			name: "markup text is not script",
			file: "a.svelte",
			text: "<p>$effect(() => { a = b })</p>",
		},
		{name: "not svelte", file: "notes.md", text: "$effect(() => { a = b })"},
	}
}

func stateCases() []analyzeCase {
	return []analyzeCase{
		{
			name: "a literal mounted flag",
			file: "a.svelte",
			text: script("$effect(() => { mounted = true; })"),
		},
		{name: "a number literal", file: "a.svelte", text: script("$effect(() => { count = 0 })")},
		{
			name: "a browser global",
			file: "a.svelte",
			text: script("$effect(() => { width = window.innerWidth; })"),
		},
		{
			name: "a stored value",
			file: "a.svelte",
			text: script("$effect(() => { theme = localStorage.theme })"),
		},
		{
			name: "one literal statement among reads",
			file: "a.svelte",
			text: script("$effect(() => { a = b; ready = true })"),
		},
		{
			name: "a compound add",
			file: "a.svelte",
			text: script("$effect(() => { total += step })"),
		},
		{
			name: "a multi line comment",
			file: "a.svelte",
			text: script("/*\n$effect(() => { a = b })\n*/"),
		},
		{
			name: "a multi line template",
			file: "a.svelte",
			text: script("const s = `\n$effect(() => { a = b })\n`"),
		},
	}
}

type lineHit struct {
	file     string
	line     int
	severity finding.Severity
}

func TestAnalyzer_Analyze(t *testing.T) {
	t.Parallel()

	for _, testCase := range slices.Concat(analyzeCases(), ignoredCases(), stateCases()) {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got := NewAnalyzer().Analyze(newContext(testCase.file, testCase.text))
			if len(got) != len(testCase.wantLines) {
				t.Fatalf("got %v, want lines %v", got, testCase.wantLines)
			}
			for idx, line := range testCase.wantLines {
				gotHit := lineHit{
					file:     got[idx].File,
					line:     got[idx].Line,
					severity: got[idx].Severity,
				}
				wantHit := lineHit{
					file:     testCase.file,
					line:     line,
					severity: finding.SeverityWarning,
				}
				if gotHit != wantHit {
					t.Fatalf("finding %d = %+v, want %+v", idx, gotHit, wantHit)
				}
			}
		})
	}
}

func TestAssignOnly_linear(t *testing.T) {
	t.Parallel()

	const unit = "$effect(() => { a = b;\n"
	_, small := assignOnly(strings.Repeat(unit, 5000))
	_, large := assignOnly(strings.Repeat(unit, 10000))
	if small == 0 || large > 3*small {
		t.Fatalf("steps for 5000 copies = %d, for 10000 copies = %d, want at most 3x", small, large)
	}
}
