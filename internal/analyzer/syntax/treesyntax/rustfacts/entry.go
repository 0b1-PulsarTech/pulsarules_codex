package rustfacts

import "path"

func IsEntry(file string) bool {
	switch path.Base(file) {
	case "main.rs", "build.rs":
		return true
	}
	dir := path.Dir(file)
	switch path.Base(dir) {
	case "examples":
		return true
	case "bin":
		return path.Base(path.Dir(dir)) == "src"
	}
	return false
}
