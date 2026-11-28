package gitexclude

func InWorkTree(base string) bool {
	_, ok := locateRepo(base)
	return ok
}
