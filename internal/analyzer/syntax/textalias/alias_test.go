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

func resolve(stack Stack[testValue], symbol string, at int) (string, bool) {
	value, outer, ok := stack.Lookup(symbol, at)
	if !ok {
		return "", false
	}
	if value.alias != "" {
		return resolve(outer, value.alias, value.at)
	}
	return value.text, value.text != ""
}

func aliasScopes() Scope[testValue] { return Scope[testValue]{} }

func TestStack_Lookup(t *testing.T) {
	t.Parallel()

	testCases := slices.Concat(aliasBasicCases(), aliasScopeCases())
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got, ok := resolve(testCase.stack(), testCase.symbol, testCase.at)
			if got != testCase.want || ok != testCase.wantOK {
				t.Fatalf("Lookup(%q, %d) = %q, %v; want %q, %v",
					testCase.symbol, testCase.at, got, ok, testCase.want, testCase.wantOK)
			}
		})
	}
}
