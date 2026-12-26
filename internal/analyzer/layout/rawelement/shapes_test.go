package rawelement

import (
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/dartfixture"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/langfixture"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
)

const (
	elementMessage = "render ToneNotice with tone and live, or FieldError under a field"
	styleMessage   = "use the moldeface popover or sheet that owns the overlay box"
	dartMessage    = "render ToneNotice with tone and live"
)

func shapeParams() pass.ParamSet {
	return pass.ParamSet{
		"shapes": []any{
			map[string]any{
				"match":   "p[role=alert]",
				"message": elementMessage,
				"files":   []any{"web/src/**"},
				"allow":   []any{"packages/moldeface/**"},
			},
			map[string]any{
				"match":   "span[role=alert]",
				"message": elementMessage,
				"files":   []any{"web/src/**"},
				"allow":   []any{"packages/moldeface/**"},
			},
			map[string]any{
				"match":   "{box-shadow: var(--tectek-shadow-overlay)}",
				"message": styleMessage,
				"allow":   []any{"packages/moldeface/**"},
			},
			map[string]any{
				"match":   "Text[style=errorStyle]",
				"message": dartMessage,
			},
		},
	}
}

type shapeWant struct {
	file       string
	line       int
	message    string
	suggestion string
}

type shapeCase struct {
	name      string
	path      string
	text      string
	dart      bool
	generated bool
	want      []shapeWant
}

func svelteShapeCases() []shapeCase {
	return append(svelteElementShapeCases(), svelteStyleShapeCases()...)
}

func svelteElementShapeCases() []shapeCase {
	return []shapeCase{
		{
			name: "svelte element with class and role",
			path: "web/src/routes/+page.svelte",
			text: `<p class="refusal" role="alert">{refusal}</p>`,
			want: []shapeWant{{
				file: "web/src/routes/+page.svelte", line: 1,
				message:    "markup p[role=alert] is written by hand in this project",
				suggestion: elementMessage,
			}},
		},
		{
			name: "svelte element with bind and tabindex",
			path: "web/src/a.svelte",
			text: `<p bind:this={box} class="warn" role="alert" tabindex="-1">`,
			want: []shapeWant{{
				file: "web/src/a.svelte", line: 1,
				message:    "markup p[role=alert] is written by hand in this project",
				suggestion: elementMessage,
			}},
		},
		{
			name: "svelte element without class",
			path: "web/src/a.svelte",
			text: `<p role="alert">{text}</p>`,
			want: []shapeWant{{
				file: "web/src/a.svelte", line: 1,
				message:    "markup p[role=alert] is written by hand in this project",
				suggestion: elementMessage,
			}},
		},
		{
			name: "multi line tag reports the tag line",
			path: "web/src/a.svelte",
			text: "<p\n  class=\"refusal\"\n  role=\"alert\"\n>{refusal}</p>\n",
			want: []shapeWant{{
				file: "web/src/a.svelte", line: 1,
				message:    "markup p[role=alert] is written by hand in this project",
				suggestion: elementMessage,
			}},
		},
		{
			name: "svelte expression role does not match a fixed value",
			path: "web/src/a.svelte",
			text: `<p class="alert" role={announce ? 'alert' : undefined}>`,
		},
		{
			name: "svelte class directive and dynamic role are quiet",
			path: "web/src/a.svelte",
			text: `<p class="notice" class:refusal={refused} role={refused ? 'alert' : 'status'}>`,
		},
		{
			name: "div wrapper is not the configured p",
			path: "web/src/a.svelte",
			text: `<div role="alert"><ToneNotice tone="error" /></div>`,
		},
		{
			name: "api component is not a raw element",
			path: "web/src/a.svelte",
			text: `<ToneNotice tone="error" text={refusal} live />`,
		},
		{
			name: "commented markup is not markup", path: "web/src/a.svelte",
			text: `<!-- <p role="alert"> -->`,
		},
	}
}

func svelteStyleShapeCases() []shapeCase {
	return []shapeCase{
		{
			name: "style block reports the property line",
			path: "web/src/a.svelte",
			text: "<style>\n.options {\n  box-shadow: var(--tectek-shadow-overlay);\n}\n</style>\n",
			want: []shapeWant{{
				file: "web/src/a.svelte", line: 3,
				message: "style box-shadow: var(--tectek-shadow-overlay) is " +
					"written by hand in this project",
				suggestion: styleMessage,
			}},
		},
		{
			name: "style block with another value is quiet", path: "web/src/a.svelte",
			text: `<style>.a { box-shadow: var(--tectek-shadow-raised); }</style>`,
		},
		{
			name: "style block with a different inset value is quiet", path: "web/src/a.svelte",
			text: `<style>.a { box-shadow: inset 0 0 0 1px var(--tectek-shadow-overlay); }</style>`,
		},
		{
			name: "commented style is quiet", path: "web/src/a.svelte",
			text: `<style>.a { /* box-shadow: var(--tectek-shadow-overlay); */ }</style>`,
		},
		{
			name: "allowed path is quiet",
			path: "packages/moldeface/src/Card.svelte",
			text: "<p role=\"alert\">x</p>\n" +
				"<style>.a { box-shadow: var(--tectek-shadow-overlay); }</style>\n",
		},
		{
			name: "files outside the configured glob are quiet",
			path: "apps/admin/App.svelte",
			text: `<p role="alert">x</p>`,
		},
		{
			name: "fixed style attribute is a style declaration",
			path: "web/src/a.svelte",
			text: `<p style="box-shadow: var(--tectek-shadow-overlay)">x</p>`,
			want: []shapeWant{{
				file: "web/src/a.svelte", line: 1,
				message: "style box-shadow: var(--tectek-shadow-overlay) is " +
					"written by hand in this project",
				suggestion: styleMessage,
			}},
		},
		{
			name: "dynamic style attribute is quiet", path: "web/src/a.svelte",
			text: `<p style={style}>x</p>`,
		},
		{
			name:      "generated file is quiet",
			path:      "web/src/generated.svelte",
			text:      `<p role="alert">x</p>`,
			generated: true,
		},
	}
}

func scriptShapeCases() []shapeCase {
	return []shapeCase{
		{
			name: "tsx element with className",
			path: "web/src/App.tsx",
			text: `<p className="warn" role="alert">{text}</p>`,
			want: []shapeWant{{
				file: "web/src/App.tsx", line: 1,
				message:    "markup p[role=alert] is written by hand in this project",
				suggestion: elementMessage,
			}},
		},
		{
			name: "jsx element with dynamic role", path: "web/src/App.jsx",
			text: `<p role={role} />`,
		},
		{
			name: "typescript string is not markup", path: "web/src/a.ts",
			text: "const markup = '<p role=\"alert\">'\n",
		},
		{
			name: "javascript string is not markup", path: "web/src/a.js",
			text: "const markup = '<p role=\"alert\">'\n",
		},
	}
}

func otherLanguageShapeCases() []shapeCase {
	return []shapeCase{
		{
			name: "dart flutter Text style widget",
			path: "lib/widgets/notice.dart",
			text: "Object build() { return Text(message, style: errorStyle); }\n",
			dart: true,
			want: []shapeWant{{
				file: "lib/widgets/notice.dart", line: 1,
				message: "markup Text[style=errorStyle] is " +
					"written by hand in this project",
				suggestion: dartMessage,
			}},
		},
		{
			name: "dart component ToneNotice is quiet", path: "lib/widgets/notice.dart",
			text: "Object build() { return ToneNotice(text: message); }\n", dart: true,
		},
		{
			name: "dart lowercase call is not a widget", path: "lib/widgets/notice.dart",
			text: "Object build() { return errorText(message); }\n", dart: true,
		},
		{
			name: "go has no markup fact", path: "cmd/app/main.go",
			text: "package main\n\nvar markup = \"<p role=\\\"alert\\\">\"\n",
		},
		{
			name: "python has no markup fact", path: "app/notice.py",
			text: "markup = '<p role=\"alert\">'\n",
		},
	}
}

func TestAnalyze_Shapes(t *testing.T) {
	t.Parallel()

	testCases := append(
		append(svelteShapeCases(), scriptShapeCases()...), otherLanguageShapeCases()...,
	)
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			files := map[string]string{testCase.path: testCase.text}
			var ctx *pass.Context
			if testCase.dart {
				ctx = dartfixture.Context(t, files)
			} else {
				ctx = langfixture.Context(t, files)
			}
			ctx.Config = &pass.AnalysisConfig{
				Analyzers: map[string]pass.AnalyzerConfig{
					ID: {Enabled: true, Params: shapeParams()},
				},
			}
			if testCase.generated {
				for idx := range ctx.ChangedFiles {
					ctx.ChangedFiles[idx].Generated = true
				}
			}
			got := NewAnalyzer().Analyze(ctx)
			if len(got) != len(testCase.want) {
				t.Fatalf("findings = %+v, want %+v", got, testCase.want)
			}
			for idx, expected := range testCase.want {
				checkShapeFinding(t, idx, got[idx], expected)
			}
		})
	}
}

type shapeFindingKey struct {
	file       string
	message    string
	suggestion string
	line       int
	severity   finding.Severity
}

func checkShapeFinding(t *testing.T, idx int, got finding.Finding, expected shapeWant) {
	t.Helper()
	gotKey := shapeFindingKey{
		file: got.File, message: got.Message, suggestion: got.Suggestion,
		line: got.Line, severity: got.Severity,
	}
	wantKey := shapeFindingKey{
		file: expected.file, message: expected.message, suggestion: expected.suggestion,
		line: expected.line, severity: finding.SeverityWarning,
	}
	if gotKey != wantKey {
		t.Fatalf("finding %d = %+v, want %+v", idx, got, expected)
	}
}

func TestAnalyze_ShapesClassWords(t *testing.T) {
	t.Parallel()

	warnFinding := []shapeWant{{
		file: "web/src/a.svelte", line: 1,
		message:    "markup .warn is written by hand in this project",
		suggestion: "use the tone class",
	}}
	testCases := []struct {
		name string
		text string
		want []shapeWant
	}{
		{
			name: "class inside template expression is not fixed",
			text: "<p class=\"card {on ? `${tone} warn ` : ''}\">x</p>",
		},
		{
			name: "class after nested braces is fixed",
			text: `<p class="{a ? {b: 1} : 2} warn">x</p>`,
			want: warnFinding,
		},
		{
			name: "class after one expression is fixed",
			text: `<p class="{tone} warn">x</p>`,
			want: warnFinding,
		},
		{
			name: "class before one expression is fixed",
			text: `<p class="warn {tone}">x</p>`,
			want: warnFinding,
		},
		{
			name: "class glued to braces is not fixed",
			text: `<p class="card-{tone} x{warn}">x</p>`,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			ctx := langfixture.Context(t, map[string]string{"web/src/a.svelte": testCase.text})
			ctx.Config = &pass.AnalysisConfig{
				Analyzers: map[string]pass.AnalyzerConfig{
					ID: {Enabled: true, Params: pass.ParamSet{
						"shapes": []any{map[string]any{
							"match": ".warn", "message": "use the tone class",
						}},
					}},
				},
			}
			got := NewAnalyzer().Analyze(ctx)
			if len(got) != len(testCase.want) {
				t.Fatalf("findings = %+v, want %+v", got, testCase.want)
			}
			for idx, expected := range testCase.want {
				checkShapeFinding(t, idx, got[idx], expected)
			}
		})
	}
}
