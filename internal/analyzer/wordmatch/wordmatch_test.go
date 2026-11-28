package wordmatch

import "testing"

func TestMatcherFind(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name     string
		terms    []string
		text     string
		wantTerm string
		wantOK   bool
	}{
		{"no terms", nil, "acme", "", false},
		{"whole word", []string{"acme"}, "built for acme today", "acme", true},
		{"case folded", []string{"acme"}, "ACME Corp", "acme", true},
		{"inside a word", []string{"acme"}, "acmeless", "", false},
		{"prefix glued", []string{"acme"}, "myacme", "", false},
		{"underscore joins", []string{"acme"}, "acme_core", "", false},
		{"punctuation splits", []string{"acme"}, "(acme)", "acme", true},
		{
			"hyphenated term",
			[]string{"zorb-trailer"},
			"Zorb-Trailer: x",
			"zorb-trailer",
			true,
		},
		{"second hit after a glued one", []string{"acme"}, "acmeless acme", "acme", true},
		{"blank term ignored", []string{" "}, "a b", "", false},
		{"first listed term wins", []string{"beta", "acme"}, "acme beta", "beta", true},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			term, found := New(testCase.terms).Find(testCase.text)
			if term != testCase.wantTerm || found != testCase.wantOK {
				t.Fatalf(
					"Find = %q, %v, want %q, %v",
					term,
					found,
					testCase.wantTerm,
					testCase.wantOK,
				)
			}
		})
	}
}

func TestMatcherEmpty(t *testing.T) {
	t.Parallel()

	if !New(nil).Empty() || New([]string{" "}).Empty() == false || New([]string{"a"}).Empty() {
		t.Fatalf("Empty reports the wrong state")
	}
}
