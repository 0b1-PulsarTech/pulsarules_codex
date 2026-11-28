package ide

import (
	"strconv"
	"strings"
)

func SafeName(name string) bool {
	const allowed = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789_.-"
	return name != "" && strings.Trim(name, allowed) == ""
}

func Display(name string) string {
	if SafeName(name) {
		return name
	}
	return strconv.Quote(name)
}

func SkipNote(name string) string {
	return "skipped (unsafe name) " + strconv.Quote(name) +
		": remove it by hand with claude mcp remove"
}

func shellQuote(name string) string {
	return "'" + strings.ReplaceAll(name, "'", `'"'"'`) + "'"
}
