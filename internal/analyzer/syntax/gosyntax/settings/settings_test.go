package settings

import (
	"fmt"
	"go/parser"
	"go/token"
	"slices"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func TestCollect(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		text string
		want []syntax.Setting
	}{
		{
			name: "keys and members set to a constant",
			text: "var conf = tls.Config{InsecureSkipVerify: true, MinVersion: tls.VersionTLS12}\n" +
				"\n" +
				"func f() {\n" +
				"\tconf.InsecureSkipVerify = false\n" +
				"\tconf.Retries, conf.Name = 3, \"x\"\n" +
				"}\n",
			want: []syntax.Setting{
				{
					Line:   2,
					Key:    "InsecureSkipVerify",
					Value:  "true",
					Beside: "InsecureSkipVerify MinVersion",
				},
				{
					Line:   2,
					Key:    "MinVersion",
					Value:  "tls.VersionTLS12",
					Beside: "InsecureSkipVerify MinVersion",
				},
				{Line: 5, Key: "InsecureSkipVerify", Value: "false"},
				{Line: 6, Key: "Retries", Value: "3"},
				{Line: 6, Key: "Name", Value: "x"},
			},
		},
		{
			name: "values that are not constants and positional literals are left out",
			text: "func f(on bool) {\n" +
				"\tconf := tls.Config{InsecureSkipVerify: on}\n" +
				"\tlist := []bool{true}\n" +
				"\tindex := map[string]bool{\"a\": true}\n" +
				"\tconf.Size, conf.Rest = size()\n" +
				"}\n",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			fset := token.NewFileSet()
			file, err := parser.ParseFile(fset, "a.go", "package a\n"+testCase.text, 0)
			if err != nil {
				t.Fatalf("parse: %v", err)
			}
			got := Collect(fset, file)
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("settings = %+v, want %+v", got, testCase.want)
			}
		})
	}
}

//nolint:paralleltest // testing.AllocsPerRun panics inside a parallel test
func TestCollect_LargeLiteralSharesItsKeys(t *testing.T) {
	const entries = 2000
	var text strings.Builder
	text.WriteString("package a\nvar names = map[Code]string{\n")
	for idx := range entries {
		fmt.Fprintf(&text, "\tCodeNumber%d: true,\n", idx)
	}
	text.WriteString("}\n")
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "a.go", text.String(), 0)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	const limit = entries / 10
	got := testing.AllocsPerRun(5, func() { Collect(fset, file) })
	if got > limit {
		t.Fatalf("Collect() allocates %v times for %d keys, want at most %d", got, entries, limit)
	}
}
