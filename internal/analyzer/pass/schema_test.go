package pass

import (
	"slices"
	"testing"
)

type crossSettings struct{ soft, hard int }

func crossSchema() Schema[crossSettings] {
	return NewSchema(
		Int("soft", "soft limit", 10, func(cfg *crossSettings, value int) { cfg.soft = value }).
			PerPath().LoosensWhenRaised(),
		Count("hard", "hard limit", 0, func(cfg *crossSettings, value int) { cfg.hard = value }),
	).Across(func(cfg crossSettings) string {
		if cfg.hard > 0 && cfg.hard <= cfg.soft {
			return "hard: must be above soft"
		}
		return ""
	})
}

func TestSchema_Decode(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name         string
		raw          ParamSet
		want         crossSettings
		wantProblems []string
	}{
		{"defaults", nil, crossSettings{soft: 10}, nil},
		{"both set", ParamSet{"soft": 5, "hard": 8}, crossSettings{soft: 5, hard: 8}, nil},
		{
			"cross rule",
			ParamSet{"soft": 5, "hard": 5},
			crossSettings{soft: 5, hard: 5},
			[]string{"hard: must be above soft"},
		},
		{
			"field and cross problems",
			ParamSet{"soft": "x", "hard": 3},
			crossSettings{soft: 10, hard: 3},
			[]string{"soft: want a whole number above 0", "hard: must be above soft"},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			schema := crossSchema()
			got, problems := schema.Decode(testCase.raw)
			if got != testCase.want {
				t.Fatalf("settings = %+v, want %+v", got, testCase.want)
			}
			if !slices.Equal(problems, testCase.wantProblems) {
				t.Fatalf("problems = %q, want %q", problems, testCase.wantProblems)
			}
			if !slices.Equal(schema.Check(testCase.raw), testCase.wantProblems) {
				t.Fatalf("Check disagrees with Decode")
			}
		})
	}
}

func TestSchema_Specs(t *testing.T) {
	t.Parallel()

	want := []ParamSpec{
		{
			Name: "soft", Kind: KindInt, Default: "10", Doc: "soft limit",
			PerPath: true, Loosens: LoosensUp,
		},
		{Name: "hard", Kind: KindCount, Default: "0", Doc: "hard limit"},
	}
	if got := crossSchema().Specs(); !slices.Equal(got, want) {
		t.Fatalf("specs = %+v, want %+v", got, want)
	}
}

func TestDescriptor_ParamNames(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name        string
		desc        Descriptor
		wantNames   []string
		wantPerPath []string
	}{
		{
			"legacy lists",
			Descriptor{Params: []string{"a", "b"}, PerPath: []string{"a"}},
			[]string{"a", "b"},
			[]string{"a"},
		},
		{
			"schema wins",
			Descriptor{Params: []string{"zz"}, Schema: crossSchema()},
			[]string{"soft", "hard"},
			[]string{"soft"},
		},
		{"neither", Descriptor{}, nil, nil},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := testCase.desc.ParamNames(); !slices.Equal(got, testCase.wantNames) {
				t.Fatalf("names = %q, want %q", got, testCase.wantNames)
			}
			if got := testCase.desc.PerPathNames(); !slices.Equal(got, testCase.wantPerPath) {
				t.Fatalf("per path = %q, want %q", got, testCase.wantPerPath)
			}
		})
	}
}
