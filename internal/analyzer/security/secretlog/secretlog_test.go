package secretlog

import (
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax/astcache"
)

func sourceOf(imports, body string) string {
	return "package acme\n\nimport (\n" + imports + ")\n\nfunc run() {\n" + body + "\n}\n"
}

func analyzeSource(t *testing.T, source string) []finding.Finding {
	t.Helper()

	return analyzeAt(t, "acme.go", source)
}

func analyzeAt(t *testing.T, name, source string) []finding.Finding {
	t.Helper()

	cache := astcache.New()
	if _, err := cache.Parse(name, []byte(source)); err != nil {
		t.Fatal(err)
	}
	return NewAnalyzer().Analyze(&pass.Context{
		Syntax:       summaries(cache, name),
		ChangedFiles: []pass.FileChange{{Path: name, Extension: ".go"}},
	})
}

func summaries(cache *astcache.Cache, path string) *syntax.Cache {
	read := func(string) ([]byte, bool) { return nil, true }
	return syntax.NewCache(
		[]syntax.Provider{gosyntax.New(cache)},
		syntax.Corpus{
			Sources: []syntax.Source{{Path: path}}, Read: read,
			Module: func() string { return "" },
		},
	)
}

func TestCheckFile(t *testing.T) {
	t.Parallel()

	const slogImport = "\t\"log/slog\"\n"
	const fmtImport = "\t\"fmt\"\n"
	testCases := []struct {
		name    string
		imports string
		body    string
		want    int
		substr  string
	}{
		{"slog value", slogImport, `slog.Info("x", "token", token)`, 1, "token"},
		{"slog attr", slogImport, `slog.Info("x", slog.String("k", apiKey))`, 1, "apiKey"},
		{"slog attr key", slogImport, `slog.Info("x", slog.Any("password", value))`, 1, "password"},
		{"slog logger method", slogImport, `logger.Warn("x", "v", cfg.Password)`, 1, "Password"},
		{"fmt println", fmtImport, `fmt.Println(apiKey)`, 1, "apiKey"},
		{"fmt fprintf", fmtImport, `fmt.Fprintf(w, "%s", clientSecret)`, 1, "clientSecret"},
		{"concatenation", fmtImport, `fmt.Println("Bearer " + authToken)`, 1, "authToken"},
		{"log printf", "\t\"log\"\n", `log.Printf("%s", password)`, 1, "password"},
		{"keyboard layout", fmtImport, `fmt.Println(keyboardLayout)`, 0, ""},
		{"bare map key", fmtImport, `fmt.Println(key)`, 0, ""},
		{"token count", fmtImport, `fmt.Println(tokenCount)`, 0, ""},
		{"redacted helper", fmtImport, `fmt.Println(redact(token))`, 0, ""},
		{"literal message", fmtImport, `fmt.Println("invalid token")`, 0, ""},
		{"sprintf is not a write", fmtImport, `_ = fmt.Sprintf("%s", token)`, 0, ""},
		{"package named token", "\t\"fmt\"\n\t\"go/token\"\n", `fmt.Println(token.NoPos)`, 0, ""},
		{"no log import", "", `logger.Info("x", token)`, 0, ""},
		{"unrelated call", fmtImport, `store.Put(token)`, 0, ""},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got := analyzeSource(t, sourceOf(testCase.imports, testCase.body))
			if len(got) != testCase.want {
				t.Fatalf("got %d findings, want %d: %v", len(got), testCase.want, got)
			}
			if testCase.substr != "" && !strings.Contains(got[0].Message, testCase.substr) {
				t.Fatalf("message %q lacks %q", got[0].Message, testCase.substr)
			}
		})
	}
}
