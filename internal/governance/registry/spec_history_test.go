package registry

func wantHistoryParams() map[string][]string {
	return map[string][]string{
		"commit-order":     {"automation", "range"},
		"generated-in-git": {"generated_in_git", "allow", "generated"},
		"commit-size": {
			"max_added",
			"generated",
			"exempt",
			"allow_mixed_generated",
		},
	}
}
