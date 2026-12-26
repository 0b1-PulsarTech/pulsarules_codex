package calls

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

type deferredCase struct {
	name string
	body string
	want bool
}

func TestCollectCalls_DeferredInLoop(t *testing.T) {
	t.Parallel()

	checkDeferredCases(t, []deferredCase{
		{"defer in range loop", "for range xs { defer mark() }", true},
		{"defer in for loop", "for index := 0; index < len(xs); index++ { defer mark() }", true},
		{"defer inside if in loop", "for range xs { if ok { defer mark() } }", true},
		{"defer inside switch in loop", "for range xs { switch { case ok: defer mark() } }", true},
		{"defer inside select in loop", "for range xs { select { default: defer mark() } }", true},
		{"defer inside plain block in loop", "for range xs { { defer mark() } }", true},
		{"defer in infinite loop", "for { defer mark() }", true},
		{
			"nested loop inner break outer repeats",
			"for range xs { for range ys { defer mark(); break } }",
			true,
		},
		{
			"nested loops labelled continue to outer",
			"outer: for range xs { for range ys { defer mark(); continue outer } }",
			true,
		},
		{
			"nested loops labelled continue outer before return",
			"outer: for range xs { for range ys { defer mark(); if ok { continue outer }; return } }",
			true,
		},
		{
			"break inside switch as last statement",
			"for range xs { defer mark(); switch { case ok: break } }",
			true,
		},
		{
			"defer in switch case ending with break",
			"for range xs { switch { case ok: defer mark(); break } }",
			true,
		},
		{
			"defer then continue then return",
			"for range xs { defer mark(); if ok { continue }; return }",
			true,
		},
		{"defer in if ending continue", "for range xs { if ok { defer mark(); continue } }", true},
		{
			"inner break then return repeats",
			"for range xs { for range ys { defer mark(); if ok { break }; return } }",
			true,
		},
		{
			"inner if break then outer return repeats",
			"for range xs { for range ys { if ok { defer mark(); break }; return } }",
			true,
		},
		{
			"defer followed by switch without default",
			"for range xs { defer mark(); switch { case ok: return } }",
			true,
		},
		{
			"switch break after defer",
			"for range xs { defer mark(); switch { case ok: break; default: break } }",
			true,
		},
		{
			"defer followed by inner continue loop",
			"for range xs { defer mark(); for range ys { continue } }",
			true,
		},
	})
}

func TestCollectCalls_DeferredNotInLoop(t *testing.T) {
	t.Parallel()

	checkDeferredCases(t, []deferredCase{
		{"defer in closure called in loop", "for range xs { func() { defer mark() }() }", false},
		{
			"defer in goroutine closure in loop",
			"for range xs { go func() { defer mark() }() }",
			false,
		},
		{
			"defer in closure passed to call",
			"for range xs { call(func() { defer mark() }) }",
			false,
		},
		{"defer before loop", "defer mark(); for range xs { }", false},
		{"defer after loop", "for range xs { }; defer mark()", false},
		{"last statement return", "for range xs { defer mark(); return }", false},
		{"last statement panic", "for range xs { defer mark(); panic(\"boom\") }", false},
		{"last statement break", "for range xs { defer mark(); break }", false},
		{
			"last statement labelled break",
			"outer: for range xs { defer mark(); break outer }",
			false,
		},
		{
			"return after continue before defer",
			"for range xs { if ok { continue }; defer mark(); return }",
			false,
		},
		{
			"error return after continue before defer",
			"for range xs { if ok { continue }; if xs == nil { return }; defer mark(); return }",
			false,
		},
		{"defer in if ending return", "for range xs { if ok { defer mark(); return } }", false},
		{"defer in if ending break", "for range xs { if ok { defer mark(); break } }", false},
		{
			"defer in default ending return",
			"for range xs { switch { case ok: x(); default: defer mark(); return } }",
			false,
		},
		{
			"defer followed by returning if else",
			"for range xs { defer mark(); if ok { return } else { panic(\"boom\") } }",
			false,
		},
		{
			"defer followed by returning switch default",
			"for range xs { defer mark(); switch { case ok: return; default: return } }",
			false,
		},
		{
			"defer followed by returning select",
			"for range xs { defer mark(); select { case <-xs: return; default: return } }",
			false,
		},
		{
			"inner loop followed by break outer",
			"outer: for range xs { for { defer mark(); break outer } }",
			false,
		},
		{"defer followed by infinite loop", "for range xs { defer mark(); for {} }", false},
		{
			"nested loops labelled break to outer",
			"outer: for range xs { for range ys { defer mark(); break outer } }",
			false,
		},
	})
}

func checkDeferredCases(t *testing.T, testCases []deferredCase) {
	t.Helper()

	const head = "package p\n\nfunc run(xs []int, ys []int, ok bool) {\n"
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			facts := collect(t, head+testCase.body+"\n}\n")
			index := slices.IndexFunc(facts.Calls, func(call syntax.Call) bool {
				return call.Name == "mark"
			})
			if index < 0 {
				t.Fatalf("no mark call in %+v", facts.Calls)
			}
			if got := facts.Calls[index].DeferredInLoop; got != testCase.want {
				t.Fatalf("DeferredInLoop = %v, want %v", got, testCase.want)
			}
		})
	}
}
