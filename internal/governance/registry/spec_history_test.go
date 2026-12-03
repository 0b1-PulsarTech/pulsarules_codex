package registry

func wantHistoryParams() map[string][]string {
	return map[string][]string{
		"commit-author":    {"expected_email"},
		"commit-order":     {"automation", "range"},
		"generated-in-git": {"generated_in_git", "allow", "generated"},
		"history-leak":     {"private_terms"},
		"root-commit":      {"root_subject"},
		"commit-size": {
			"max_added",
			"generated",
			"exempt",
			"allow_mixed_generated",
			"derived",
		},
	}
}
