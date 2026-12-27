package filerole

import (
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
)

type converterCase struct {
	name   string
	source string
	want   string
}

func TestAnalyzeConverterSpecIsNotAPort(t *testing.T) {
	t.Parallel()

	runConverterCases(t, converterSpecCases())
	runConverterCases(t, converterDirectiveCases())
}

func runConverterCases(t *testing.T, testCases []converterCase) {
	t.Helper()
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			files := map[string]string{"svc/a.go": testCase.source, "svc/b.go": "package svc\n"}
			hits := analyze(t, files, "svc/a.go", pass.ParamSet{"roles": "ports"})
			messages := make([]string, 0, len(hits))
			for _, found := range hits {
				messages = append(messages, found.Message)
			}
			if got := strings.Join(messages, "; "); got != testCase.want {
				t.Fatalf("messages = %q, want %q", got, testCase.want)
			}
		})
	}
}

func converterSpecCases() []converterCase {
	const (
		marked   = "// goverter:output:file x_gen.go\ntype converter interface{ Convert(string) string }\n"
		unmarked = "type store interface{ Load() }\n"
		head     = "package svc\n\n"
		flagged  = "interface converter is declared outside ports.go"
		storeHit = "interface store is declared outside ports.go"
	)
	return []converterCase{
		{name: "a marked converter is silent", source: head + "//goverter:converter\n" + marked},
		{name: "a spaced directive counts", source: head + "// goverter:converter\n" + marked},
		{name: "an unmarked interface is reported", source: head + marked, want: flagged},
		{
			name:   "only the unmarked one of two is reported",
			source: head + "//goverter:converter\n" + marked + "\n" + unmarked,
			want:   storeHit,
		},
		{
			name:   "a directive above a block with one interface marks it",
			source: head + "//goverter:converter\ntype (\n\tconverter interface{ Convert() }\n)\n",
		},
		{
			name: "other types in the block do not count as interfaces",
			source: head + "//goverter:converter\ntype (\n\trow struct{}\n\n" +
				"\tconverter interface{ Convert() }\n)\n",
		},
	}
}

func converterDirectiveCases() []converterCase {
	const (
		marked   = "// goverter:output:file x_gen.go\ntype converter interface{ Convert(string) string }\n"
		head     = "package svc\n\n"
		flagged  = "interface converter is declared outside ports.go"
		storeHit = "interface store is declared outside ports.go"
	)
	return []converterCase{
		{
			name: "a directive above a block with two interfaces marks neither",
			source: head + "//goverter:converter\ntype (\n\tconverter interface{ Convert() }\n" +
				"\tstore interface{ Load() }\n)\n",
			want: flagged + "; " + storeHit,
		},
		{
			name:   "a blank line detaches the directive",
			source: head + "//goverter:converter\n\n" + marked,
			want:   flagged,
		},
		{
			name:   "prose naming the directive is not the directive",
			source: head + "// Not a goverter:converter spec.\n" + marked,
			want:   flagged,
		},
		{
			name:   "a trailing comment of the line above does not mark",
			source: head + "var _ = 0 //goverter:converter\n" + marked,
			want:   flagged,
		},
	}
}
