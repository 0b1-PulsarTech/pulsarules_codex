package searchintent

import "path/filepath"

func (one search) targets() []string {
	if len(one.paths) == 0 {
		return nonEmpty(one.cwd)
	}
	dirs := make([]string, 0, len(one.paths))
	for _, target := range one.paths {
		if !filepath.IsAbs(target) && one.cwd != "" {
			target = filepath.Join(one.cwd, target)
		}
		dirs = append(dirs, target)
	}
	return dirs
}
