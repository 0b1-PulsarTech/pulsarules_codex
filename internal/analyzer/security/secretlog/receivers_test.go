package secretlog

import "testing"

func TestCheckFile_Receivers(t *testing.T) {
	t.Parallel()

	const both = "\t\"log/slog\"\n\t\"net/http\"\n"
	const slogImport = "\t\"log/slog\"\n"
	const logImport = "\t\"log\"\n"
	testCases := []struct {
		name    string
		imports string
		body    string
		path    string
		want    int
	}{
		{"local type method", slogImport, `m.Info(token)`, "acme.go", 0},
		{"http error", both, `http.Error(rw, token, 401)`, "acme.go", 0},
		{"logger value", slogImport, `logger.Info("x", "token", token)`, "acme.go", 1},
		{"field logger", slogImport, `s.logger.Info("x", "k", token)`, "acme.go", 1},
		{"camel log receiver", logImport, `reqLog.Printf("%s", token)`, "acme.go", 1},
		{"unrelated receiver", logImport, `buf.Printf("%s", token)`, "acme.go", 0},
		{
			"slog default var",
			slogImport,
			"l := slog.Default()\nl.Info(\"x\", \"k\", token)",
			"acme.go",
			1,
		},
		{"slog new var", slogImport, "l := slog.New(h)\nl.Warn(\"x\", \"k\", token)", "acme.go", 1},
		{
			"slog with var",
			slogImport,
			"l := slog.With(\"a\", 1)\nl.Error(\"x\", \"k\", token)",
			"acme.go",
			1,
		},
		{"log new var", logImport, "l := log.New(w, \"\", 0)\nl.Println(token)", "acme.go", 1},
		{"other var", slogImport, "l := build()\nl.Info(\"x\", \"k\", token)", "acme.go", 0},
		{"test file", slogImport, `slog.Info("x", "token", token)`, "acme_test.go", 0},
		{"string conversion", slogImport, `slog.Info("x", "k", string(token))`, "acme.go", 1},
		{
			"attr key with call value",
			slogImport,
			`slog.Info("x", slog.String("token", redact(t)))`,
			"acme.go",
			0,
		},
		{
			"pair key with call value",
			slogImport,
			`slog.Info("x", "token", redact(t))`,
			"acme.go",
			0,
		},
		{
			"attr key with plain value",
			slogImport,
			`slog.Info("x", slog.String("token", t))`,
			"acme.go",
			1,
		},
		{"next token", slogImport, `slog.Info("x", "k", nextToken)`, "acme.go", 0},
		{"page token", slogImport, `slog.Info("x", "k", pageToken)`, "acme.go", 0},
		{"token url", slogImport, `slog.Info("x", "k", tokenURL)`, "acme.go", 0},
		{"password policy", slogImport, `slog.Info("x", "k", passwordPolicy)`, "acme.go", 0},
		{"endpoint", slogImport, `slog.Info("x", "k", tokenEndpoint)`, "acme.go", 0},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got := analyzeAt(t, testCase.path, sourceOf(testCase.imports, testCase.body))
			if len(got) != testCase.want {
				t.Fatalf("got %d findings, want %d: %v", len(got), testCase.want, got)
			}
		})
	}
}
