package registry

func wantStrictParams() map[string][]string {
	return map[string][]string{
		"forbidden-import":   {"imports", "allow_tests"},
		"file-role":          {"roles", "min_files"},
		"assertion-position": {"enabled"},
	}
}
