package lexer

import "testing"

func TestIsDirectiveLine_Python(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		line string
		want bool
	}{
		{"# noqa: E501", true},
		{"# type: ignore[attr-defined]", true},
		{"# pylint: disable=unused-argument", true},
		{"# pyright: ignore", true},
		{"# fmt: off", true},
		{"# pragma: no cover", true},
		{"#!/usr/bin/env python3", true},
		{"# pulsarules:ignore test-comment", true},
		{"# explain the retry", false},
		{"# explain the noqa usage", false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.line, func(t *testing.T) {
			t.Parallel()

			if got := IsDirectiveLine(DialectPython, testCase.line); got != testCase.want {
				t.Errorf("IsDirectiveLine(%q) = %v, want %v", testCase.line, got, testCase.want)
			}
		})
	}
}

func TestDialectPython_BodyStripsTheHash(t *testing.T) {
	t.Parallel()

	if got := CommentBody("#   why", DialectPython.Syntax()); got != "why" {
		t.Errorf("CommentBody = %q, want why", got)
	}
	if got := CommentBody("#", DialectPython.Syntax()); got != "" {
		t.Errorf("CommentBody of a bare hash = %q, want empty", got)
	}
}
