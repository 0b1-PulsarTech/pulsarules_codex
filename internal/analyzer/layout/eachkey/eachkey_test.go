package eachkey

import (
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

type analyzeCase struct {
	name      string
	file      string
	text      string
	wantLines []int
}

func analyzeCases() []analyzeCase {
	return []analyzeCase{
		{
			name:      "unkeyed each",
			file:      "a.svelte",
			text:      "<ul>\n{#each rows as row}\n<li>{row}</li>\n{/each}\n</ul>",
			wantLines: []int{2},
		},
		{name: "keyed by id", file: "a.svelte", text: "{#each rows as row (row.id)}<li />{/each}"},
		{
			name:      "keyed by index",
			file:      "a.svelte",
			text:      "{#each rows as row, idx (idx)}<li />{/each}",
			wantLines: []int{1},
		},
		{
			name: "index var with another key",
			file: "a.svelte",
			text: "{#each rows as row, idx (row.id)}<li />{/each}",
		},
		{
			name:      "index var with no key",
			file:      "a.svelte",
			text:      "{#each rows as row, idx}<li />{/each}",
			wantLines: []int{1},
		},
		{
			name:      "destructured unkeyed",
			file:      "a.svelte",
			text:      "{#each rows as { id, name }}<li />{/each}",
			wantLines: []int{1},
		},
		{
			name: "destructured keyed",
			file: "a.svelte",
			text: "{#each rows as { id, name } (id)}<li />{/each}",
		},
		{
			name:      "destructured default call is not a key",
			file:      "a.svelte",
			text:      "{#each rows as { id = f(1) }}<li />{/each}",
			wantLines: []int{1},
		},
		{
			name: "nested call in key",
			file: "a.svelte",
			text: "{#each rows as row (key(row))}<li />{/each}",
		},
		{
			name: "cast in the iterable",
			file: "a.svelte",
			text: "{#each (rows as Row[]) as row (row.id)}<li />{/each}",
		},
		{name: "each without as", file: "a.svelte", text: "{#each { length: 3 }}<li />{/each}"},
		{name: "else and if blocks", file: "a.svelte", text: "{#if x}a{:else}b{/if}"},
		{
			name:      "two blocks",
			file:      "a.svelte",
			text:      "{#each a as x}\n{/each}\n{#each b as y (y.id)}\n{/each}\n{#each c as z}\n{/each}",
			wantLines: []int{1, 5},
		},
		{
			name: "script and comment text",
			file: "a.svelte",
			text: "<script>\nconst s = '{#each a as b}'\n</script>\n<!-- {#each a as b} -->",
		},
		{name: "not svelte", file: "notes.md", text: "{#each a as b}"},
	}
}

func quotedCases() []analyzeCase {
	return []analyzeCase{
		{
			name: "quoted bracket in a default",
			file: "a.svelte",
			text: "{#each rows as { id, label = fmt(\"a(b\") }, i (id)}<li />{/each}",
		},
		{
			name: "quoted brace in a default",
			file: "a.svelte",
			text: "{#each rows as { id, label = \"}\" } (id)}<li />{/each}",
		},
		{
			name:      "quoted paren in the iterable",
			file:      "a.svelte",
			text:      "{#each foo(\")\") as row}<li />{/each}",
			wantLines: []int{1},
		},
		{
			name: "template literal bracket in a key",
			file: "a.svelte",
			text: "{#each rows as row (`(${row.id}`)}<li />{/each}",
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

	for _, testCase := range append(analyzeCases(), quotedCases()...) {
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
