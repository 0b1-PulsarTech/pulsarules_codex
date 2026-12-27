package disk

import (
	"fmt"
	"os"
)

func MakePrivateDir(dir string) error {
	if err := os.MkdirAll(dir, ModeDirPrivate); err != nil {
		return fmt.Errorf("mkdir %q: %w", dir, err)
	}
	return nil
}
