package registry

func wantCliParams() map[string][]string {
	return map[string][]string{
		"cli-exit-code": {"allowed", "paths"},
	}
}
