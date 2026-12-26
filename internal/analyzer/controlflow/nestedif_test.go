package controlflow

import (
	"fmt"
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/dartfixture"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/scriptfixture"
)

func nestedIfLines(ctx *pass.Context, params map[string]any) []string {
	ctx.Config = &pass.AnalysisConfig{Analyzers: map[string]pass.AnalyzerConfig{
		ID: {Enabled: true, Params: params},
	}}
	var got []string
	for _, hit := range NewAnalyzer().Analyze(ctx) {
		if hit.AnalyzerID != ID+"/nested-if" {
			continue
		}
		got = append(got, fmt.Sprintf("%d:%s", hit.Line, hit.Message))
	}
	return got
}

type nestedIfCase struct {
	name string
	body string
	want []string
}

func pulsarulesReports() []nestedIfCase {
	return []nestedIfCase{
		{
			name: "branch_test.go checks a finding inside a subtest",
			body: `for _, testCase := range testCases {
	t.Run(testCase.name, func(t *testing.T) {
		if testCase.wantFinding {
			if len(got) != 1 {
				t.Fatalf("findings = %+v", got)
			}
			if got[0].Severity != finding.SeverityError {
				t.Errorf("severity = %v", got[0].Severity)
			}
			if !strings.Contains(got[0].Message, testCase.branch) {
				t.Errorf("message %q", got[0].Message)
			}
			return
		}
	})
}`,
			want: []string{"5:nested if complexity 3, limit 3"},
		},
		{
			name: "pathalias discover.go skips a types key",
			body: `for decoder.More() {
	if open == '{' {
		key, err := decoder.Token()
		if err != nil {
			return
		}
		if key == "types" {
			if decoder.Decode(&skipped) != nil {
				return
			}
			continue
		}
	}
	if found, ok := nextString(decoder); ok {
		return
	}
}`,
			want: []string{"4:nested if complexity 4, limit 3"},
		},
		{
			name: "opencode.go removes the skills unless kept",
			body: `if !ctx.KeepSkills {
	if err := removeSkills(dest, &report); err != nil {
		return
	}
	if err := removeAgents(ctx.Base, &report); err != nil {
		return
	}
	if err := agentfile.Remove(ctx.Index, dest, &report); err != nil {
		return
	}
}`,
			want: []string{"3:nested if complexity 3, limit 3"},
		},
		{
			name: "compose.go unmarshals a pattern or a rule",
			body: `if member.IsPattern() {
	if err := safeyaml.Unmarshal(member.Meta, &pattern); err != nil {
		return
	}
	id = pattern.ID
} else {
	if err := safeyaml.Unmarshal(member.Meta, &rule); err != nil {
		return
	}
	id = rule.ID
}`,
			want: []string{"3:nested if complexity 3, limit 3"},
		},
	}
}

func siblingRepoReports() []nestedIfCase {
	const pairingBody = `for _, testCase := range testCases {
	t.Run(testCase.name, func(t *testing.T) {
		if testCase.wantStatus == http.StatusOK {
			if got := rec.Header().Get(cacheControlHeader); got != "no-store" {
				t.Fatalf("Cache-Control = %q", got)
			}
			if err := protojson.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
				t.Fatalf("unmarshal response: %v", err)
			}
			if resp.GetQr().GetQrPayload() != testCase.wantPayload {
				t.Fatalf("qr_payload = %q", resp.GetQr().GetQrPayload())
			}
			return
		}
	})
}`
	return []nestedIfCase{
		{
			name: "unofake graphql.go gates a request that is not a login",
			body: `if !isLogin(envelope.OperationName) {
	if srv.rateLimit(rw) {
		return
	}
	if srv.opts.GraphQLStatus != 0 {
		return
	}
	if code := srv.authorize(req); code != "" {
		return
	}
	if srv.opts.DataError != "" {
		return
	}
}`,
			want: []string{"3:nested if complexity 4, limit 3"},
		},
		{
			name: "wasabizap main.go runs a subcommand",
			body: `if len(os.Args) > 1 {
	if isSubcommand, err := runSubcommand(os.Args[1], os.Args[2:]); isSubcommand {
		if err != nil {
			os.Exit(1)
		}
		return
	}
}`,
			want: []string{"3:nested if complexity 3, limit 3"},
		},
		{
			name: "pairing_test.go pair session body",
			body: pairingBody,
			want: []string{"5:nested if complexity 3, limit 3"},
		},
		{
			name: "pairing_test.go session QR body",
			body: "var resp hermestafetav1.GetSessionQRResponse\n" + pairingBody,
			want: []string{"6:nested if complexity 3, limit 3"},
		},
		{
			name: "provisioning_test.go checks a created session",
			body: `for _, testCase := range testCases {
	t.Run(testCase.name, func(t *testing.T) {
		if testCase.wantStatus == http.StatusCreated {
			if err := protojson.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
				t.Fatalf("unmarshal response: %v", err)
			}
			if resp.GetSession().GetSessionId() != testCase.wantRef {
				t.Fatalf("session id = %q", resp.GetSession().GetSessionId())
			}
			if resp.GetSession().
				GetStatus().
				GetState() !=
				provisioning {
				t.Fatalf("state = %v", resp.GetSession())
			}
			return
		}
	})
}`,
			want: []string{"5:nested if complexity 3, limit 3"},
		},
	}
}

func terectekReports() []nestedIfCase {
	return []nestedIfCase{
		{
			name: "surveyrun_test.go seeds a flow run",
			body: `t.Run(testCase.name, func(t *testing.T) {
	if !testCase.noRun {
		if err := db.QueryRow(ctx, flowSQL).Scan(&flowID); err != nil {
			t.Fatalf("seed flow: %v", err)
		}
		if testCase.scoreQuestion {
			if _, err := db.Exec(ctx, actionSQL, flowID); err != nil {
				t.Fatalf("seed action node: %v", err)
			}
		}
		if err := db.QueryRow(ctx, nodeSQL).Scan(&nodeID); err != nil {
			t.Fatalf("seed node: %v", err)
		}
		if err != nil {
			t.Fatalf("start run: %v", err)
		}
		if _, err = db.Exec(ctx, dateSQL, run.ID); err != nil {
			t.Fatalf("date the run: %v", err)
		}
	}
})`,
			want: []string{"4:nested if complexity 7, limit 3"},
		},
		{
			name: "a weight under the limit is silent",
			body: `if first {
	if second {
		return
	}
	if third {
		return
	}
}`,
		},
	}
}

func TestAnalyze_NestedIfReportedByNestif(t *testing.T) {
	t.Parallel()

	testCases := slices.Concat(pulsarulesReports(), siblingRepoReports(), terectekReports())
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			source := "package foo\nfunc subject() {\n" + testCase.body + "\n}\n"
			got := nestedIfLines(goContext(t, source), map[string]any{paramMinIfComplexity: 3})
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("findings = %q, want %q", got, testCase.want)
			}
		})
	}
}

func TestAnalyze_NestedIfDefaultLimit(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		body string
		want []string
	}{
		{
			name: "four stays under the default limit",
			body: "if a {\n\tif b {\n\t}\n\tif b {\n\t}\n\tif b {\n\t}\n\tif b {\n\t}\n}",
		},
		{
			name: "five reaches the default limit",
			body: "if a {\n\tif b {\n\t\tif c {\n\t\t} else {\n\t\t}\n\t}\n\tif b {\n\t}\n}",
			want: []string{"3:nested if complexity 5, limit 5"},
		},
		{
			name: "else if costs one and no depth",
			body: "if a {\n\tif b {\n\t} else if c {\n\t} else if d {\n\t} else if e {\n\t} else {\n\t}\n}",
			want: []string{"3:nested if complexity 5, limit 5"},
		},
		{
			name: "loops and switches add no weight",
			body: "if a {\n\tfor range b {\n\t\tswitch {\n\t\tdefault:\n\t\t\tif c {\n\t\t\t}\n" +
				"\t\t}\n\t}\n}",
		},
		{
			name: "an if in a condition closure is not counted",
			body: "if a(func() bool {\n\tif b {\n\t\tif c {\n\t\t\tif d {\n\t\t\t\tif e {\n" +
				"\t\t\t\t}\n\t\t\t}\n\t\t}\n\t}\n\treturn true\n}) {\n}",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			source := "package foo\nfunc subject() {\n" + testCase.body + "\n}\n"
			got := nestedIfLines(goContext(t, source), nil)
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("findings = %q, want %q", got, testCase.want)
			}
		})
	}
}

func TestAnalyze_NestedIfAcrossLanguages(t *testing.T) {
	t.Parallel()

	const script = "export function subject(a: boolean, b: boolean) {\n" +
		"  run(() => {\n    if (a) {\n      if (b) {\n        if (a) {}\n" +
		"      } else if (a) {\n      } else {\n      }\n    }\n  });\n}\n"
	const python = "def subject(a, b):\n    def inner():\n        if a:\n            if b:\n" +
		"                if a:\n                    pass\n            elif a:\n" +
		"                pass\n            else:\n                pass\n"
	const dart = "void subject(bool a, bool b) {\n  run(() {\n    if (a) {\n      if (b) {\n" +
		"        if (a) {}\n      } else if (a) {\n      } else {}\n    }\n  });\n}\n"

	testCases := []struct {
		name    string
		path    string
		content string
		context func(*testing.T, map[string]string) *pass.Context
		want    []string
	}{
		{
			name: "typescript", path: "subject.ts", content: script,
			context: scriptfixture.Context,
			want:    []string{"3:nested if complexity 5, limit 5"},
		},
		{
			name: "python", path: "subject.py", content: python,
			context: scriptfixture.Context,
			want:    []string{"3:nested if complexity 5, limit 5"},
		},
		{
			name: "dart", path: "subject.dart", content: dart,
			context: dartfixture.Context,
			want:    []string{"3:nested if complexity 5, limit 5"},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			ctx := testCase.context(t, map[string]string{testCase.path: testCase.content})
			got := nestedIfLines(ctx, nil)
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("findings = %q, want %q", got, testCase.want)
			}
		})
	}
}

func TestAnalyze_NestedIfNolintAlias(t *testing.T) {
	t.Parallel()

	const nest = "if a {\n\t\tif b {\n\t\t}\n\t}\n"
	testCases := []struct {
		name   string
		source string
		want   []string
	}{
		{
			name: "above a function covers every nest in it",
			source: "//nolint:funlen,nestif // table-driven\nfunc subject() {\n\trun(func() {\n\t" +
				nest + "\t})\n}\n",
		},
		{
			name:   "on the if line covers that if",
			source: "func subject() {\n\tif a { //nolint:nestif // why\n\t\tif b {\n\t\t}\n\t}\n}\n",
		},
		{
			name:   "above an if covers it",
			source: "func subject() {\n\t// nolint:NestIf\n\t" + nest + "}\n",
		},
		{
			name:   "above an if leaves the next one",
			source: "func subject() {\n\t//nolint:nestif // why\n\t" + nest + "\t" + nest + "}\n",
			want:   []string{"8:nested if complexity 1, limit 1"},
		},
		{
			name:   "on the func line covers only that line",
			source: "func subject() { //nolint:nestif // why\n\t" + nest + "}\n",
			want:   []string{"3:nested if complexity 1, limit 1"},
		},
		{
			name:   "another linter keeps the finding",
			source: "//nolint:funlen // why\nfunc subject() {\n\t" + nest + "}\n",
			want:   []string{"4:nested if complexity 1, limit 1"},
		},
		{
			name:   "a bare directive is not the alias",
			source: "//nolint\nfunc subject() {\n\t" + nest + "}\n",
			want:   []string{"4:nested if complexity 1, limit 1"},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			ctx := goContext(t, "package foo\n"+testCase.source)
			got := nestedIfLines(ctx, map[string]any{paramMinIfComplexity: 1})
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("findings = %q, want %q", got, testCase.want)
			}
		})
	}
}

func TestAnalyze_LimitsCarryASize(t *testing.T) {
	t.Parallel()

	source := "package foo\n\nfunc (one First) run() {\n" +
		"\tif one.ok {\n\t\tfor {\n\t\t\tfor {\n\t\t\t\tfor {\n" +
		"\t\t\t\t\tif one.ok {\n\t\t\t\t\t\tif one.ok {\n\t\t\t\t\t\t}\n" +
		"\t\t\t\t\t}\n\t\t\t\t}\n\t\t\t}\n\t\t}\n\t}\n}\n"
	ctx := goContext(t, source)
	ctx.Config = &pass.AnalysisConfig{Analyzers: map[string]pass.AnalyzerConfig{
		ID: {Enabled: true, Params: map[string]any{paramMinIfComplexity: 3}},
	}}
	want := []finding.Size{
		{Of: "nesting depth in First.run", Value: 5, IsAdvisory: true},
		{Of: "nesting depth in First.run", Value: 6, IsAdvisory: true},
		{Of: "nested ifs in First.run", Value: 3, IsAdvisory: true},
	}
	hits := NewAnalyzer().Analyze(ctx)
	got := make([]finding.Size, 0, len(hits))
	for _, hit := range hits {
		got = append(got, hit.Size)
	}
	if !slices.Equal(got, want) {
		t.Errorf("sizes = %+v, want %+v", got, want)
	}
}
