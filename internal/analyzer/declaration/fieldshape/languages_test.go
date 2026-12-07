package fieldshape

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/declaration/fieldshape/mirror"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

type dialect struct {
	lang  language.ID
	ext   string
	embed string
	stamp string
}

func dialects() []dialect {
	return []dialect{
		{
			language.Go, ".go", "embed AdvanceInput in ParkInput",
			"extract them into one struct such as Timestamps and embed it in each shape",
		},
		{
			language.TypeScript,
			".ts",
			"include AdvanceInput in ParkInput with an & intersection or extends",
			"extract type Timestamps = {...} and intersect it with & in each shape",
		},
		{
			language.Svelte,
			".svelte",
			"include AdvanceInput in ParkInput with an & intersection or extends",
			"extract type Timestamps = {...} and intersect it with & in each shape",
		},
		{
			language.Python, ".py", "hold a AdvanceInput dataclass field in ParkInput",
			"extract a frozen dataclass Timestamps and hold it as a field in each shape",
		},
		{
			language.Dart, ".dart", "hold a final AdvanceInput field in ParkInput",
			"extract a Timestamps class and hold it as a final field in each shape",
		},
	}
}

func inLanguage(scene scenario, lang language.ID, ext string) scenario {
	moved := map[string][]syntax.Shape{}
	for file, shapes := range scene.shapes {
		moved[file[:len(file)-len(".go")]+ext] = shapes
	}
	movedFlows := map[string][]syntax.TypeFlow{}
	for file, flows := range scene.flows {
		movedFlows[file[:len(file)-len(".go")]+ext] = flows
	}
	scene.shapes, scene.flows, scene.lang = moved, movedFlows, lang
	return scene
}

func advice(t *testing.T, scene scenario) []string {
	t.Helper()

	found := analyze(t, scene)
	got := make([]string, 0, len(found))
	for _, item := range found {
		got = append(got, item.Suggestion)
	}
	return got
}

func TestAnalyze_SameSignalsInEveryLanguage(t *testing.T) {
	t.Parallel()

	advance := "ID string; CurrentNodeID string; Answers string"
	subset := scenario{shapes: map[string][]syntax.Shape{
		"acme/run.go": {
			typed("AdvanceInput", 3, advance), typed("ParkInput", 9, advance+"; ResumeAt string"),
		},
	}}
	converted := withFlows(twin("acme/a.go", "Booking", "acme/a.go", "Appointment"),
		"acme/a.go", syntax.TypeFlow{
			Func: "toAppointment", Inputs: []syntax.TypeRef{ref("acme", "Booking")},
			Outputs: []syntax.TypeRef{ref("acme", "Appointment")},
		})
	for _, spoken := range dialects() {
		t.Run(string(spoken.lang), func(t *testing.T) {
			t.Parallel()

			got := advice(t, inLanguage(subset, spoken.lang, spoken.ext))
			if !slices.Equal(got, []string{spoken.embed}) {
				t.Fatalf("subset advice = %q, want %q", got, spoken.embed)
			}
			got = advice(
				t,
				inLanguage(stampedFamily("Alpha", "Beta", "Gamma"), spoken.lang, spoken.ext),
			)
			if !slices.Equal(got, []string{spoken.stamp}) {
				t.Fatalf("bookkeeping advice = %q, want %q", got, spoken.stamp)
			}
			assertFindings(t, inLanguage(converted, spoken.lang, spoken.ext), nil)
			off := withParams(converted, pass.ParamSet{mirror.ParamSkipConverted: false})
			if found := run(t, inLanguage(off, spoken.lang, spoken.ext)); len(found) != 1 {
				t.Fatalf("converted pair with the param off = %q, want one finding", found)
			}
		})
	}
}

func TestAnalyze_ComponentProps(t *testing.T) {
	t.Parallel()

	pair := func(lang language.ID, ext, name string) scenario {
		return scenario{lang: lang, shapes: map[string][]syntax.Shape{
			"web/A" + ext: {typed(name, 3, twinBody+"; extraA string")},
			"web/B" + ext: {typed(name, 9, twinBody+"; extraB string")},
		}}
	}
	props := pair(language.Svelte, ".svelte", "Props")
	const fieldsOf = "owner, mode, limit, zone"
	testCases := []struct {
		name  string
		scene scenario
		want  []string
	}{
		{"svelte Props against Props", props, nil},
		{
			"param off",
			withParams(props, pass.ParamSet{mirror.ParamSkipComponentProps: false}),
			reported("web/A.svelte", "Props", "web/B.svelte", "Props", fieldsOf),
		},
		{
			"svelte shapes of other names", pair(language.Svelte, ".svelte", "Tab"),
			reported("web/A.svelte", "Tab", "web/B.svelte", "Tab", fieldsOf),
		},
		{
			"Props in plain ts files", pair(language.TypeScript, ".ts", "Props"),
			reported("web/A.ts", "Props", "web/B.ts", "Props", fieldsOf),
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			assertFindings(t, testCase.scene, testCase.want)
		})
	}
}

func TestAnalyze_ModulesFollowTheManifest(t *testing.T) {
	t.Parallel()

	shapes := map[string][]syntax.Shape{
		"acme/one/a.py": {typed("Alpha", 3, twinBody+"; first string")},
		"acme/two/b.py": {typed("Beta", 9, twinBody+"; second string")},
	}
	apart := scenario{lang: language.Python, shapes: shapes, files: map[string]string{
		"acme/one/pyproject.toml": "[project]\n", "acme/two/pyproject.toml": "[project]\n",
	}}
	together := scenario{lang: language.Python, shapes: shapes, files: map[string]string{
		"acme/pyproject.toml": "[project]\n",
	}}
	assertFindings(t, apart, nil)
	want := []string{
		"acme/one/a.py:3:Alpha repeats the fields owner, mode, limit, zone of Beta (acme/two/b.py:9)",
	}
	assertFindings(t, together, want)
}
