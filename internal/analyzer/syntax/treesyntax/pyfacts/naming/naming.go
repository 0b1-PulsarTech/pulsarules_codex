package naming

import "strings"

func IsScreaming(name string) bool {
	trimmed := strings.TrimLeft(name, "_")
	return trimmed != "" && strings.ToUpper(trimmed) == trimmed &&
		strings.ToLower(trimmed) != trimmed
}
