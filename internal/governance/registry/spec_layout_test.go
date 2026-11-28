package registry

func wantLayoutParams() map[string][]string {
	return map[string][]string{
		"top-level-dirs": {"allowed"},
		"raw-ui-element": {"elements", "atoms_dir"},
	}
}
