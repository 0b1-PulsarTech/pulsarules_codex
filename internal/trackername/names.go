package trackername

const (
	DefaultServer   = "tracker"
	DefaultURLEnv   = "TRACKER_URL"
	DefaultTokenEnv = "TRACKER_TOKEN"
	maxNameLen      = 64
)

type Names struct {
	Server   string
	URLEnv   string
	TokenEnv string
}

func (names Names) Resolved() Names {
	return Names{
		Server:   orDefault(names.Server, DefaultServer),
		URLEnv:   orDefault(names.URLEnv, DefaultURLEnv),
		TokenEnv: orDefault(names.TokenEnv, DefaultTokenEnv),
	}
}

func orDefault(value, fallback string) string {
	if value == "" {
		return fallback
	}
	return value
}

func Matcher(server string) string {
	return "mcp__" + server + "__.*"
}

func FamilyMatcher(server, base string) string {
	members := base + "|" + base + "-[A-Za-z0-9_-]+"
	if server != base {
		members = server + "|" + members
	}
	return "mcp__(" + members + ")__.*"
}

func ValidServer(name string) bool {
	// A double underscore would split the host's mcp__<server>__<tool> name in two.
	if name == "" || len(name) > maxNameLen || !isAlnumByte(name[0]) {
		return false
	}
	for idx := range len(name) {
		char := name[idx]
		if !isWordByte(char) && char != '-' {
			return false
		}
		if char == '_' && idx+1 < len(name) && name[idx+1] == '_' {
			return false
		}
	}
	return true
}

func ValidEnv(name string) bool {
	if name == "" || len(name) > maxNameLen || (name[0] >= '0' && name[0] <= '9') {
		return false
	}
	for idx := range len(name) {
		if !isWordByte(name[idx]) {
			return false
		}
	}
	return true
}

func isWordByte(char byte) bool {
	return char == '_' || (char >= '0' && char <= '9') ||
		(char >= 'a' && char <= 'z') || (char >= 'A' && char <= 'Z')
}

func isAlnumByte(char byte) bool {
	return char != '_' && isWordByte(char)
}
