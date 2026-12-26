package logcall

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

func TestPredicates(t *testing.T) {
	t.Parallel()

	slogImport := syntax.Ref{Package: slogPackage}
	testCases := []struct {
		name       string
		lang       language.ID
		call       syntax.Call
		any        bool
		structured bool
	}{
		{"go slog", language.Go, callOf("slog", slogPackage, "Info"), true, true},
		{"go logger value", language.Go, callOf("logger", "", "Info"), true, true},
		{"go field logger", language.Go, callOf("relay.logger", "", "Warn"), true, true},
		{"go std log", language.Go, callOf("log", "log", "Printf"), true, false},
		{"go fmt", language.Go, callOf("fmt", "fmt", "Println"), true, false},
		{"go other receiver", language.Go, callOf("store", "", "Info"), false, false},
		{"python logging", language.Python, callOf("logging", "logging", "info"), true, true},
		{"python logger", language.Python, callOf("logger", "", "exception"), true, true},
		{"python print", language.Python, callOf("", "", "print"), true, false},
		{"typescript logger", language.TypeScript, callOf("this.logger", "", "error"), true, true},
		{"typescript console", language.TypeScript, callOf("console", "", "log"), true, false},
		{"dart logger", language.Dart, callOf("_logger", "", "severe"), true, true},
		{"dart print", language.Dart, callOf("", "", "print"), true, false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			file := &syntax.File{Language: testCase.lang, Refs: []syntax.Ref{slogImport}}
			isAny, _ := Any(file)
			isStructured, _ := Structured(file)
			got := []bool{isAny(testCase.call), isStructured(testCase.call)}
			if want := []bool{testCase.any, testCase.structured}; !slices.Equal(got, want) {
				t.Fatalf("any, structured = %v, want %v", got, want)
			}
		})
	}
}

func callOf(receiver, imported, name string) syntax.Call {
	return syntax.Call{Receiver: receiver, Package: imported, Name: name}
}

func TestPredicates_UnknownLanguage(t *testing.T) {
	t.Parallel()

	file := &syntax.File{Language: language.SQL}
	if _, ok := Any(file); ok {
		t.Fatal("Any() judged a SQL file")
	}
	if _, ok := Structured(file); ok {
		t.Fatal("Structured() judged a SQL file")
	}
}
