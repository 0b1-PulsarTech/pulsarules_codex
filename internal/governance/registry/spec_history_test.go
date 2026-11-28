package registry

func wantHistoryParams() map[string][]string {
	return map[string][]string{
		"commit-size": {"max_added", "generated", "exempt", "allow_mixed_generated", "generated_in_git"},
	}
}
