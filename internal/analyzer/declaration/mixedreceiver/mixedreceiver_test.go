package mixedreceiver

import "testing"

func TestAnalyze(t *testing.T) {
	t.Parallel()

	testCases := []analyzeCase{
		{
			name: "a validate by value beside a pointer register",
			files: map[string]string{
				"app/a.go": `package app

type Flags struct{}

func (flags *Flags) Register() {}

func (flags Flags) Validate() error { return nil }
`,
			},
			want: []string{
				"app/a.go:7:type Flags mixes pointer and value receivers",
			},
		},
		{
			name: "two files warn on the changed one",
			files: map[string]string{
				"app/a.go": `package app

type Flags struct{}

func (flags *Flags) Register() {}
`,
				"app/b.go": `package app

func (flags Flags) Validate() error { return nil }
`,
			},
			changed: []string{"app/b.go"},
			want: []string{
				"app/b.go:3:type Flags mixes pointer and value receivers",
			},
		},
		{
			name: "a dictated String does not excuse the other value method",
			files: map[string]string{
				"app/a.go": `package app

type Tally struct{}

func (tally *Tally) Add() {}

func (tally Tally) Report() string { return "" }

func (tally Tally) String() string { return "" }
`,
			},
			want: []string{
				"app/a.go:7:type Tally mixes pointer and value receivers",
			},
		},
		{
			name: "a generic type is judged like any other",
			files: map[string]string{
				"app/a.go": `package app

type Set[Elem comparable] struct{}

func (set *Set[Elem]) Add(item Elem) {}

func (set Set[Elem]) Has(item Elem) bool { return false }
`,
			},
			want: []string{
				"app/a.go:7:type Set mixes pointer and value receivers",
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

func TestAnalyze_Signatures(t *testing.T) {
	t.Parallel()

	testCases := []analyzeCase{
		{
			name: "Set with an int is not the flag.Value method",
			files: map[string]string{
				"app/a.go": `package app

type Box struct{}

func (box *Box) Set(value int) {}

func (box Box) Get() int { return 0 }
`,
			},
			want: []string{
				"app/a.go:7:type Box mixes pointer and value receivers",
			},
		},
		{
			name: "Append with a line is not encoding.TextAppender",
			files: map[string]string{
				"app/a.go": `package app

type Log struct{}

func (log *Log) Append(line string) {}

func (log Log) Lines() {}
`,
			},
			want: []string{
				"app/a.go:7:type Log mixes pointer and value receivers",
			},
		},
		{
			name: "a method a repository interface asks for still counts",
			files: map[string]string{
				"app/a.go": `package app

type Binder interface{ Bind() }

type Form struct{}

func (form *Form) Bind() {}

func (form Form) Validate() error { return nil }
`,
			},
			want: []string{
				"app/a.go:9:type Form mixes pointer and value receivers",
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
