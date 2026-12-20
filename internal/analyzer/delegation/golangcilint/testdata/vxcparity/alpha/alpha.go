package alpha

import "os"

func Clean(name string) {
	os.Remove(name)
}

func unusedHelper() int {
	return 1
}
