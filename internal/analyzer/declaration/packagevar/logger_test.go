package packagevar

func loggerCases() []levelVarCase {
	const pre = "package p\n\nimport (\n\t\"log\"\n\t\"log/slog\"\n)\n\n"
	return []levelVarCase{
		{
			name: "module loggers exempt",
			files: map[string]string{
				"a.go": pre + "var logger = slog.New(handler)\n\nvar audit = log.New(out, \"\", 0)\n\n" +
					"var scoped = slog.With(\"module\", \"a\")\n\nvar root = slog.Default()\n\n" +
					"var child = slog.New(handler).With(\"module\", \"a\").WithGroup(\"b\")\n\n" +
					"func use(logger *slog.Logger) { logger = logger.With(\"id\", 1) }\n",
			},
		},
		{
			name: "loggers rebound by a function flagged",
			files: map[string]string{
				"a.go": pre + "var logger = slog.Default()\n\nvar audit = log.New(out, \"\", 0)\n",
				"b.go": "package p\n\nfunc SetLogger(next *slog.Logger) { logger = next }\n\n" +
					"func hold() **log.Logger { return &audit }\n",
			},
			want: []string{"a.go:8:package-level var logger", "a.go:10:package-level var audit"},
		},
		{
			name: "log handler flagged",
			files: map[string]string{
				"a.go": pre + "var handler = slog.NewTextHandler(log.Writer(), nil)\n",
			},
			want: []string{"a.go:8:package-level var handler"},
		},
		{
			name:  "logger without a value flagged",
			files: map[string]string{"a.go": pre + "var logger *slog.Logger\n"},
			want:  []string{"a.go:8:package-level var logger"},
		},
	}
}
