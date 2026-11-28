package commitrange

const Default = "@{upstream}..HEAD"

func Resolve(history string) (rng string, isExplicit bool) {
	// Only the default range may stay silent: a branch with no upstream has nothing to read.
	if history != "" {
		return history, true
	}
	return Default, false
}
