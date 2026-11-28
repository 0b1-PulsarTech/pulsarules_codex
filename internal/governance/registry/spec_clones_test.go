package registry

func wantClonesParams() map[string][]string {
	return map[string][]string{
		"cross-package-clone": {"min_packages", "min_statements", "allow"},
		"type-name-collision": {"allow", "min_packages", "suffixes"},
	}
}
