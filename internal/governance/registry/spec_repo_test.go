package registry

func wantRepoParams() map[string][]string {
	return map[string][]string{
		"agent-tooling-files": {"paths", "allow"},
		"foreign-source":      {"forbidden_languages", "allow"},
	}
}
