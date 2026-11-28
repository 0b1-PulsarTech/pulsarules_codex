package registry

func wantToolingParams() map[string][]string {
	return map[string][]string{
		"go-mod-sibling-replace": {"ignore"},
		"formatter-drift": {
			"formatters",
			"max_line_length",
			"concurrency",
			"timeout_seconds",
		},
	}
}
