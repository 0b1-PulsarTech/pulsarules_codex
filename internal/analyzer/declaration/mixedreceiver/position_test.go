package mixedreceiver

import (
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
)

func TestAnalyze_Position(t *testing.T) {
	t.Parallel()

	testCases := []analyzeCase{
		{
			name: "the finding sits on the changed method of the smaller side",
			files: map[string]string{
				"app/a.go": `package app

type Item struct{}

func (item *Item) Add() {}

func (item *Item) Put() {}

func (item Item) Get() {}
`,
			},
			want: []string{
				"app/a.go:9:type Item mixes pointer and value receivers",
			},
		},
		{
			name: "a changed method of the larger side anchors when the smaller did not change",
			files: map[string]string{
				"app/a.go": `package app

type Item struct{}

func (item *Item) Add() {}

func (item *Item) Put() {}
`,
				"app/b.go": `package app

func (item Item) Get() {}
`,
			},
			changed: []string{"app/a.go"},
			want: []string{
				"app/a.go:5:type Item mixes pointer and value receivers",
			},
		},
		{
			name: "a tie anchors on the value method",
			files: map[string]string{
				"app/a.go": `package app

type Item struct{}

func (item Item) Get() {}

func (item *Item) Add() {}
`,
			},
			want: []string{
				"app/a.go:5:type Item mixes pointer and value receivers",
			},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			checkSpots(t, testCase)
		})
	}
}

func TestAnalyze_Reporting(t *testing.T) {
	t.Parallel()

	testCases := []analyzeCase{
		{
			name: "a change to a dictated method alone stays silent",
			files: map[string]string{
				"app/a.go": `package app

type Item struct{}

func (item *Item) Add() {}

func (item Item) Get() {}
`,
				"app/b.go": `package app

func (item Item) String() string { return "" }
`,
			},
			changed: []string{"app/b.go"},
		},
		{
			name: "two mixed types warn once each",
			files: map[string]string{
				"app/a.go": `package app

type Item struct{}

type Other struct{}

func (item *Item) Add() {}

func (item Item) Get() {}

func (other *Other) Add() {}

func (other Other) Get() {}
`,
			},
			want: []string{
				"app/a.go:9:type Item mixes pointer and value receivers",
				"app/a.go:13:type Other mixes pointer and value receivers",
			},
		},
		{
			name: "an invalid except pattern is a config finding",
			files: map[string]string{
				"app/a.go": `package app

type Item struct{}
`,
			},
			params: pass.ParamSet{"except": []any{"Re*port"}},
			want: []string{
				".pulsarules.yaml:0:mixed-receivers: invalid except entry \"Re*port\"",
			},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			checkSpots(t, testCase)
		})
	}
}
