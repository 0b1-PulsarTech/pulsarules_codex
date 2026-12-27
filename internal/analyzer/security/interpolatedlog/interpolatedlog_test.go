package interpolatedlog

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/dartfixture"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/langfixture"
)

func TestAnalyze(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		path    string
		content string
		want    []string
	}{
		{
			"go messages built from data", "a.go",
			"package a\n\nimport (\n\t\"fmt\"\n\t\"log/slog\"\n)\n\n" +
				"func run(id string) {\n" +
				"\tslog.Info(fmt.Sprintf(\"load %s\", id))\n" +
				"\tlogger.ErrorContext(ctx, \"load \"+id)\n" +
				"\tslog.Info(\"load\", slog.String(\"id\", id))\n" +
				"\tslog.Info(\"load\", \"key\", fmt.Sprintf(\"%s-1\", id))\n" +
				"\tslog.Info(\"load \" + \"user\")\n" +
				"\tfmt.Println(fmt.Sprintf(\"load %s\", id))\n}\n",
			[]string{"a.go:10", "a.go:9"},
		},
		{
			"python messages built from data", "a.py",
			"import logging\nlogger = logging.getLogger(__name__)\n" +
				"logger.info(f\"load {user}\")\n" +
				"logger.info(\"load %s\" % user)\n" +
				"logger.info(\"load {}\".format(user))\n" +
				"logging.error(\"load \" + user)\n" +
				"logger.log(logging.INFO, f\"load {user}\")\n" +
				"logger.info(\"load %s\", user)\n" +
				"logger.info(\"load\", extra={\"id\": f\"{user}\"})\n" +
				"logger.info(f\"load\")\n" +
				"print(f\"load {user}\")\n",
			[]string{"a.py:3", "a.py:4", "a.py:5", "a.py:6", "a.py:7"},
		},
		{
			"typescript messages built from data", "a.ts",
			"logger.info(`load ${id}`);\nthis.logger.error(\"load \" + id);\n" +
				"logger.info({ id }, `load ${id}`);\n" +
				"logger.info(\"load\", { id });\nlogger.info(`load`);\nconsole.log(`load ${id}`);\n" +
				"dialog.info(`load ${id}`);\n",
			[]string{"a.ts:1", "a.ts:2", "a.ts:3"},
		},
		{
			"go loggers built in the call", "a.go",
			"package a\n\nimport \"log/slog\"\n\nfunc run(id string) {\n" +
				"\tslog.Default().Info(\"load \" + id)\n" +
				"\tservice.logger.With(\"a\", 1).Warn(\"load \" + id)\n" +
				"\tstore.Open(id).Info(\"load \" + id)\n}\n",
			[]string{"a.go:6", "a.go:7"},
		},
		{
			"python imported and chained loggers", "a.py",
			"import logging\nfrom app.log import logger\n" +
				"logger.info(f\"load {user}\")\n" +
				"logging.getLogger(__name__).info(f\"load {user}\")\n" +
				"self.logger.bind(id=1).info(f\"load {user}\")\n" +
				"dialog.open().info(f\"load {user}\")\n",
			[]string{"a.py:3", "a.py:4", "a.py:5"},
		},
		{
			"typescript imported and chained loggers", "a.ts",
			"import { logger } from \"./log\";\nlogger.info(`load ${id}`);\n" +
				"this.logger.child({}).info(`load ${id}`);\ngetLogger().warn(`load ${id}`);\n",
			[]string{"a.ts:2", "a.ts:3", "a.ts:4"},
		},
		{
			"test file", "a.test.ts", "logger.info(`load ${id}`);\n", nil,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			ctx := langfixture.Context(t, map[string]string{testCase.path: testCase.content})
			got := langfixture.Spots(NewAnalyzer().Analyze(ctx))
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("Analyze() = %v, want %v", got, testCase.want)
			}
		})
	}
}

func TestAnalyze_Dart(t *testing.T) {
	t.Parallel()

	const source = `void run(String id) {
  _logger.info('load $id');
  logger.warning('load ' + id);
  _logger.info('load', id);
  _logger.info('load');
  print('load $id');
  Logger('app').info('load $id');
}
`
	ctx := dartfixture.Context(t, map[string]string{"lib/a.dart": source})
	want := []string{"lib/a.dart:2", "lib/a.dart:3", "lib/a.dart:7"}
	if got := langfixture.Spots(NewAnalyzer().Analyze(ctx)); !slices.Equal(got, want) {
		t.Fatalf("Analyze() = %v, want %v", got, want)
	}
}

func TestAnalyze_SkipsGenerated(t *testing.T) {
	t.Parallel()

	ctx := langfixture.Context(t, map[string]string{"a.ts": "logger.info(`load ${id}`);\n"})
	ctx.ChangedFiles[0].Generated = true
	if got := NewAnalyzer().Analyze(ctx); len(got) != 0 {
		t.Fatalf("Analyze() = %+v, want none", got)
	}
}
