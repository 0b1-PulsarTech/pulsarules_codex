package modules

import (
	"slices"
	"strings"
	"testing"

	ts "github.com/odvcencio/gotreesitter"
	"github.com/odvcencio/gotreesitter/grammars/python"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func TestCollect_Imports(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name       string
		lines      []string
		want       []syntax.Import
		wantNested []syntax.Import
	}{
		{name: "no imports", lines: []string{"x = 1"}},
		{
			name:  "plain statement with several names",
			lines: []string{"import os, requests, helpers.util as util"},
			want: []syntax.Import{
				{Literal: "os", Line: 1, Group: GroupStdlib, Binds: "os="},
				{Literal: "requests", Line: 1, Group: GroupThirdParty, Binds: "requests="},
				{Literal: "helpers.util", Line: 1, Group: GroupThirdParty, Binds: "util=*"},
			},
		},
		{
			name: "from statements and relative forms",
			lines: []string{
				"from __future__ import annotations", "from os.path import join",
				"from requests import get", "from . import sibling", "from ..pkg import mod",
				"from .a.b import c",
			},
			want: []syntax.Import{
				{Literal: "__future__", Line: 1, Group: GroupStdlib},
				{Literal: "os.path", Line: 2, Group: GroupStdlib, Binds: "join=join"},
				{Literal: "requests", Line: 3, Group: GroupThirdParty, Binds: "get=get"},
				{Literal: ".", Line: 4, Group: GroupLocal, Binds: "sibling=sibling"},
				{Literal: "..pkg", Line: 5, Group: GroupLocal, Binds: "mod=mod"},
				{Literal: ".a.b", Line: 6, Group: GroupLocal, Binds: "c=c"},
			},
		},
		{
			name: "aliased, wrapped and wildcard names",
			lines: []string{
				"from alpha import (", "    load as read,", "    dump,", ")", "from beta import *",
				"import gamma.delta",
			},
			want: []syntax.Import{
				{Literal: "alpha", Line: 1, Group: GroupThirdParty, Binds: "read=load dump=dump"},
				{Literal: "beta", Line: 5, Group: GroupThirdParty},
				{Literal: "gamma.delta", Line: 6, Group: GroupThirdParty, Binds: "gamma="},
			},
		},
		{
			name:  "only module level imports count",
			lines: []string{"import sys", "def run():", "    import json"},
			want:  []syntax.Import{{Literal: "sys", Line: 1, Group: GroupStdlib, Binds: "sys="}},
			wantNested: []syntax.Import{
				{Literal: "json", Line: 3, Group: GroupStdlib, Binds: "json="},
			},
		},
		{
			name: "nested imports stay out of Imports",
			lines: []string{
				"def load():", "    from .lazy import local",
				"try:", "    from fast import engine", "except ImportError:",
				"    from slow import engine",
				"if TYPE_CHECKING:", "    from types_mod import Shape",
			},
			wantNested: []syntax.Import{
				{Literal: ".lazy", Line: 2, Group: GroupLocal, Binds: "local=local"},
				{Literal: "fast", Line: 4, Group: GroupThirdParty, Binds: "engine=engine"},
				{Literal: "slow", Line: 6, Group: GroupThirdParty, Binds: "engine=engine"},
				{Literal: "types_mod", Line: 8, Group: GroupThirdParty, Binds: "Shape=Shape"},
			},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			source := []byte(strings.Join(testCase.lines, "\n") + "\n")
			lang := python.Language()
			tree, err := ts.NewParser(lang).ParseStrict(source)
			if err != nil {
				t.Fatalf("parse: %v", err)
			}
			defer tree.Release()
			got := Collect(tree.RootNode(), lang, source)
			if !slices.Equal(got.Imports, testCase.want) {
				t.Fatalf("Imports = %+v, want %+v", got.Imports, testCase.want)
			}
			if !slices.Equal(got.Nested, testCase.wantNested) {
				t.Fatalf("Nested = %+v, want %+v", got.Nested, testCase.wantNested)
			}
			wantGroups := []string{"stdlib", "third-party", "local"}
			if len(testCase.want) == 0 {
				wantGroups = nil
			}
			if !slices.Equal(got.Groups, wantGroups) {
				t.Fatalf("Groups = %v, want %v", got.Groups, wantGroups)
			}
		})
	}
}

func TestIsStdlib(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		module string
		want   bool
	}{
		{module: "os", want: true},
		{module: "__future__", want: true},
		{module: "zoneinfo", want: true},
		{module: "_compression", want: true},
		{module: "cgi", want: true},
		{module: "telnetlib", want: true},
		{module: "lib2to3", want: true},
		{module: "distutils", want: true},
		{module: "__main__", want: true},
		{module: "requests", want: false},
		{module: "", want: false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.module, func(t *testing.T) {
			t.Parallel()

			if got := isStdlib(testCase.module); got != testCase.want {
				t.Fatalf("isStdlib(%q) = %v, want %v", testCase.module, got, testCase.want)
			}
		})
	}
}
