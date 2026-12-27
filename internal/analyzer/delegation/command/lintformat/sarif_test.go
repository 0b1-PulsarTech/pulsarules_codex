package lintformat

import (
	"os"
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
)

func TestDecodeSARIFFixtures(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		file string
		want []Diagnostic
	}{
		{
			name: "golangci-lint with gosec",
			file: "testdata/golangci_gosec.sarif",
			want: []Diagnostic{
				{
					Code:    "errcheck",
					File:    "main.go",
					Line:    12,
					Message: "Error return value of `os.Open` is not checked",
				},
				{
					Code:    "gosec",
					File:    "main.go",
					Line:    4,
					Message: "G501: Blocklisted import crypto/md5: weak cryptographic primitive",
				},
				{
					Code:    "gosec",
					File:    "main.go",
					Line:    10,
					Message: "G401: Use of weak cryptographic primitive",
				},
			},
		},
		{
			name: "ruff with file uris",
			file: "testdata/ruff.sarif",
			want: []Diagnostic{
				{
					Code:       "f401",
					File:       "/work/acme/bad.py",
					Line:       1,
					Message:    "`os` imported but unused",
					Suggestion: "Remove unused import: `os`",
				},
				{
					Code:    "s602",
					File:    "/work/acme/bad.py",
					Line:    5,
					Message: "`subprocess` call with `shell=True` identified, security issue",
				},
			},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			raw, err := os.ReadFile(testCase.file)
			if err != nil {
				t.Fatalf("read fixture: %v", err)
			}
			got, err := DecodeSARIF(raw)
			if err != nil {
				t.Fatalf("decode: %v", err)
			}
			for idx := range got {
				if got[idx].Severity != finding.SeverityError {
					t.Errorf("item %d severity = %v, want error", idx, got[idx].Severity)
				}
				got[idx].Severity = 0
			}
			if !slices.Equal(got, testCase.want) {
				t.Errorf("got %+v, want %+v", got, testCase.want)
			}
		})
	}
}

func TestDecodeSARIFMapping(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		body string
		want []Diagnostic
	}{
		{
			name: "levels map to severities and rule id falls back",
			body: `{"version":"2.1.0","runs":[{"tool":{"driver":{"name":"t","rules":[
				{"id":"R3","defaultConfiguration":{"level":"error"}}]}},"results":[
				{"ruleId":"A","level":"note","message":{"text":"n"}},
				{"ruleId":"B","level":"none","message":{"text":"z"}},
				{"rule":{"id":"C"},"level":"warning","message":{"text":"w"}},
				{"ruleId":"D","message":{"text":"d"}},
				{"ruleIndex":0,"message":{"text":"i"}}]}]}`,
			want: []Diagnostic{
				{Code: "a", Severity: finding.SeverityInfo, Message: "n"},
				{Code: "b", Severity: finding.SeverityInfo, Message: "z"},
				{Code: "c", Severity: finding.SeverityWarning, Message: "w"},
				{Code: "d", Severity: finding.SeverityWarning, Message: "d"},
				{Code: "r3", Severity: finding.SeverityError, Message: "i"},
			},
		},
		{
			name: "suppressed and unchanged results are skipped",
			body: `{"version":"2.1.0","runs":[{"tool":{"driver":{"name":"t"}},"results":[
				{"ruleId":"A","message":{"text":"a"},"suppressions":[{"kind":"inSource"}]},
				{"ruleId":"B","message":{"text":"b"},"baselineState":"unchanged"},
				{"ruleId":"C","message":{"text":"c"},"baselineState":"new"}]}]}`,
			want: []Diagnostic{{Code: "c", Severity: finding.SeverityWarning, Message: "c"}},
		},
		{
			name: "a reminder is marked",
			body: `{"version":"2.1.0","runs":[{"tool":{"driver":{"name":"t"}},"results":[
				{"ruleId":"A","message":{"text":"a"},"properties":{"reminder":true}}]}]}`,
			want: []Diagnostic{
				{Code: "a", Severity: finding.SeverityWarning, Message: "a", IsReminder: true},
			},
		},
		{
			name: "several tools prefix the code with the tool name",
			body: `{"version":"2.1.0","runs":[
				{"tool":{"driver":{"name":"Alpha"}},"results":[{"ruleId":"R1","message":{"text":"a"}}]},
				{"tool":{"driver":{"name":"beta"}},"results":[{"ruleId":"R1","message":{"text":"b"}}]}]}`,
			want: []Diagnostic{
				{Code: "alpha_r1", Severity: finding.SeverityWarning, Message: "a"},
				{Code: "beta_r1", Severity: finding.SeverityWarning, Message: "b"},
			},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got, err := DecodeSARIF([]byte(testCase.body))
			if err != nil || !slices.Equal(got, testCase.want) {
				t.Errorf("got %+v, %v, want %+v", got, err, testCase.want)
			}
		})
	}
}

func TestDecodeSARIFSelection(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		body string
		want []Diagnostic
	}{
		{
			name: "rule default level is found by id when ruleIndex is absent",
			body: `{"version":"2.1.0","runs":[{"tool":{"driver":{"name":"t","rules":[
				{"id":"py.sqli","defaultConfiguration":{"level":"error"}}]}},"results":[
				{"ruleId":"py.sqli","message":{"text":"q"}}]}]}`,
			want: []Diagnostic{{Code: "py_sqli", Severity: finding.SeverityError, Message: "q"}},
		},
		{
			name: "pass, not applicable and informational kinds are skipped",
			body: `{"version":"2.1.0","runs":[{"tool":{"driver":{"name":"t"}},"results":[
				{"ruleId":"A","kind":"pass","message":{"text":"a"}},
				{"ruleId":"B","kind":"notApplicable","message":{"text":"b"}},
				{"ruleId":"C","kind":"informational","message":{"text":"c"}},
				{"ruleId":"D","kind":"fail","message":{"text":"d"}}]}]}`,
			want: []Diagnostic{{Code: "d", Severity: finding.SeverityWarning, Message: "d"}},
		},
		{
			name: "absent baseline and unaccepted suppressions",
			body: `{"version":"2.1.0","runs":[{"tool":{"driver":{"name":"t"}},"results":[
				{"ruleId":"A","message":{"text":"a"},"baselineState":"absent"},
				{"ruleId":"B","message":{"text":"b"},"suppressions":[{"kind":"external","status":"accepted"}]},
				{"ruleId":"C","message":{"text":"c"},"suppressions":[{"kind":"external","status":"rejected"}]},
				{"ruleId":"D","message":{"text":"d"},"suppressions":[{"kind":"external","status":"underReview"}]}]}]}`,
			want: []Diagnostic{
				{Code: "c", Severity: finding.SeverityWarning, Message: "c"},
				{Code: "d", Severity: finding.SeverityWarning, Message: "d"},
			},
		},
		{
			name: "message id is the text fallback",
			body: `{"version":"2.1.0","runs":[{"tool":{"driver":{"name":"t"}},"results":[
				{"ruleId":"A","message":{"id":"rule.msg"}}]}]}`,
			want: []Diagnostic{
				{Code: "a", Severity: finding.SeverityWarning, Message: "rule.msg"},
			},
		},
		{
			name: "a rule index outside the rule list is ignored",
			body: `{"version":"2.1.0","runs":[{"tool":{"driver":{"name":"t","rules":[
				{"id":"R0","defaultConfiguration":{"level":"error"}}]}},"results":[
				{"ruleId":"A","ruleIndex":-1,"message":{"text":"a"}},
				{"ruleId":"B","ruleIndex":1,"message":{"text":"b"}}]}]}`,
			want: []Diagnostic{
				{Code: "a", Severity: finding.SeverityWarning, Message: "a"},
				{Code: "b", Severity: finding.SeverityWarning, Message: "b"},
			},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got, err := DecodeSARIF([]byte(testCase.body))
			if err != nil || !slices.Equal(got, testCase.want) {
				t.Errorf("got %+v, %v, want %+v", got, err, testCase.want)
			}
		})
	}
}

func TestDecodeSARIFLocations(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		body string
		want []Diagnostic
	}{
		{
			name: "uris are decoded and a dotted rule is made a code",
			body: `{"version":"2.1.0","runs":[{"tool":{"driver":{"name":"t"}},"results":[
				{"ruleId":"go.lang.X-1","message":{"text":"m"},"locations":[{"physicalLocation":{
				"artifactLocation":{"uri":"src/my%20file.go"},"region":{"startLine":7}}}]}]}]}`,
			want: []Diagnostic{{
				Code: "go_lang_x_1", Severity: finding.SeverityWarning,
				File: "src/my file.go", Line: 7, Message: "m",
			}},
		},
		{
			name: "non-file schemes give no path and odd relative uris survive",
			body: `{"version":"2.1.0","runs":[{"tool":{"driver":{"name":"t"}},"results":[
				{"ruleId":"A","message":{"text":"a"},"locations":[{"physicalLocation":{
				"artifactLocation":{"uri":"https://example.test/x.go"}}}]},
				{"ruleId":"B","message":{"text":"b"},"locations":[{"physicalLocation":{
				"artifactLocation":{"uri":"c#/x.cs"}}}]},
				{"ruleId":"C","message":{"text":"c"},"locations":[{"physicalLocation":{
				"artifactLocation":{"uri":"a:b/x.go"}}}]},
				{"ruleId":"D","message":{"text":"d"},"locations":[{"physicalLocation":{
				"artifactLocation":{"uri":"file:///work/my%20file.go"}}}]}]}]}`,
			want: []Diagnostic{
				{Code: "a", Severity: finding.SeverityWarning, Message: "a"},
				{Code: "b", Severity: finding.SeverityWarning, File: "c#/x.cs", Message: "b"},
				{Code: "c", Severity: finding.SeverityWarning, File: "a:b/x.go", Message: "c"},
				{
					Code: "d", Severity: finding.SeverityWarning,
					File: "/work/my file.go", Message: "d",
				},
			},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got, err := DecodeSARIF([]byte(testCase.body))
			if err != nil || !slices.Equal(got, testCase.want) {
				t.Errorf("got %+v, %v, want %+v", got, err, testCase.want)
			}
		})
	}
}

func TestDecodeSARIFRejects(t *testing.T) {
	t.Parallel()

	for name, body := range map[string]string{
		"not json":      "nope",
		"wrong version": `{"version":"1.0.0","runs":[]}`,
		"no version":    `{"runs":[]}`,
	} {
		if _, err := DecodeSARIF([]byte(body)); err == nil {
			t.Errorf("%s: want an error", name)
		}
	}
}
