package registry

func wantToolingParams() map[string][]string {
	return map[string][]string{
		"go-mod-sibling-replace": {"ignore"},
	}
}
