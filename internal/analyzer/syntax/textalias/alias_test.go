package textalias

import (
	"slices"
	"testing"
)

type testValue struct {
	text  string
	alias string
	at    int
}

type sourceCase struct {
	name   string
	stack  func() Stack[testValue]
	symbol string
	at     int
	want   string
	wantOK bool
}

func textValue(text string) testValue { return testValue{text: text} }

func link(name string, at int) testValue { return testValue{alias: name, at: at} }

func testRead(value testValue, outer Stack[testValue]) (string, bool) {
	if value.alias != "" {
		return outer.Source(value.alias, value.at, testRead)
	}
	return value.text, value.text != ""
}

func aliasScopes() *Scope[testValue] { return new(Scope[testValue]) }

func TestStack_Source(t *testing.T) {
	t.Parallel()

	testCases := slices.Concat(aliasBasicCases(), aliasScopeCases())
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got, ok := testCase.stack().Source(testCase.symbol, testCase.at, testRead)
			if got != testCase.want || ok != testCase.wantOK {
				t.Fatalf("Source(%q, %d) = %q, %v; want %q, %v",
					testCase.symbol, testCase.at, got, ok, testCase.want, testCase.wantOK)
			}
		})
	}
}
