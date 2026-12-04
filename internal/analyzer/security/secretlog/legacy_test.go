package secretlog

import (
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/oracletest"
)

func TestFindingsMatchLegacyGoWalk(t *testing.T) {
	t.Parallel()

	corpus := oracletest.NewCorpus(t, map[string]string{
		"synthetic.go": syntheticGo(), "synthetic_test.go": syntheticGo(),
	})
	reporter := NewAnalyzer().reporter
	legacy := make([]finding.Finding, 0, len(corpus.Paths))
	for _, fc := range corpus.Changes() {
		file := corpus.Cache.Get(fc.Path)
		legacy = append(legacy, legacyCheckFile(corpus.Cache.FileSet(), fc, file, reporter)...)
	}
	oracletest.RequireSame(t, legacy, NewAnalyzer().Analyze(corpus.Context()))
}

func syntheticGo() string {
	return `package synthetic

import (
	"fmt"
	"log"
	"log/slog"
	. "log/slog"
	"net/http"
)

type server struct{ logger *slog.Logger }

func run(srv server, token, apiKey, password string, cfg config, w http.ResponseWriter) {
	l := slog.New(nil)
	l.Info("x", "k", token)
	srv.logger.Warn("x", "k", cfg.Password)
	slog.Info("x", slog.String("k", apiKey), slog.Any("password", cfg))
	slog.Info("x", slog.String("token", redact(token)), "token", redact(token))
	slog.Info("x", slog.String("token", "a"+token), slog.Int("secret", len(token)))
	fmt.Println("Bearer "+token, string(password), []byte(apiKey), *(&token), -len(token))
	fmt.Fprintf(w, "%s", cfg.clientSecret, tokens[0], tokens[1:])
	log.Printf("%s", password)
	log.New(w, "p", 0).Println(token)
	getLogger().Info(token)
	http.Error(w, token, 401)
	Info("x", String("k", token))
	other := build()
	other.Info(token)
	nextToken, tokenCount := fmt.Sprint(token), 1
	fmt.Println(nextToken, tokenCount, token.NoPos)
}

var _ = func() { fmt.Println(secretValue, "secret") }

func tail() {
	log := slog.Default()
	log.Warn("x", "token", token)
}
`
}
