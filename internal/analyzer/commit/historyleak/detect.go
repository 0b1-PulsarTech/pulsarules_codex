package historyleak

import (
	"net/netip"
	"path"
	"strings"
)

const (
	detectHomePath = "home-path"
	detectIPv4     = "ipv4"
)

func isDetector(name string) bool {
	return name == detectHomePath || name == detectIPv4
}

func isNameByte(char byte) bool {
	return isDigit(char) || char >= 'a' && char <= 'z' || char >= 'A' && char <= 'Z' ||
		char == '.' || char == '_' || char == '-'
}

func isDigit(char byte) bool { return char >= '0' && char <= '9' }

func isLetter(char byte) bool { return char >= 'a' && char <= 'z' || char >= 'A' && char <= 'Z' }

func isLetterOrDigit(char byte) bool { return isLetter(char) || isDigit(char) || char == '_' }

func hasHomePath(text string) bool {
	for _, layout := range []string{"/home/", "/var/home/", "/Users/"} {
		for from := 0; from < len(text); {
			idx := strings.Index(text[from:], layout)
			if idx < 0 {
				break
			}
			at := from + idx
			from = at + len(layout)
			if isPathStart(text, at) && isRealUser(text[from:]) {
				return true
			}
		}
	}
	return hasWindowsHome(text)
}

func isPathStart(text string, at int) bool {
	return at == 0 || strings.IndexByte(" \t\"'`=:([{,;<>|@/", text[at-1]) >= 0
}

func hasWindowsHome(text string) bool {
	for _, marker := range []string{`:\users\`, `:\\users\\`} {
		for at := 1; at+len(marker) <= len(text); at++ {
			if !strings.EqualFold(text[at:at+len(marker)], marker) {
				continue
			}
			if isLetter(text[at-1]) && isRealUser(text[at+len(marker):]) {
				return true
			}
		}
	}
	return false
}

func isRealUser(rest string) bool {
	end := 0
	for end < len(rest) && (isNameByte(rest[end]) || rest[end] == '/') {
		end++
	}
	if end == 0 || strings.HasPrefix(rest, "..") {
		return false
	}
	user, _, _ := strings.Cut(strings.TrimPrefix(path.Clean("/"+rest[:end]), "/"), "/")
	if user == "" {
		return false
	}
	switch strings.ToLower(user) {
	case "user", "username", "you", "your", "yourname", "name", "me", "someone", "example",
		"test", "tester", "alice", "bob", "dev", "foo", "bar", "runner", "linuxbrew",
		"public", "shared", "default", "guest":
		return false
	}
	return true
}

func hasIPv4(text string) bool {
	for pos := 0; pos < len(text); {
		if !isDigit(text[pos]) {
			pos++
			continue
		}
		end := pos
		for end < len(text) && (isDigit(text[end]) || text[end] == '.') {
			end++
		}
		isBounded := (pos == 0 || !isLetterOrDigit(text[pos-1]) && text[pos-1] != '.') &&
			(end == len(text) || !isLetterOrDigit(text[end]))
		token := strings.TrimRight(text[pos:end], ".")
		if isBounded && !isVersionLike(text, pos, token) && isRoutable(token) {
			return true
		}
		pos = end
	}
	return false
}

func isRoutable(token string) bool {
	addr, err := netip.ParseAddr(token)
	if err != nil || !addr.Is4() {
		return false
	}
	for _, benign := range []string{
		"0.0.0.0/32", "127.0.0.0/8", "224.0.0.0/3",
		"192.0.2.0/24", "198.51.100.0/24", "203.0.113.0/24",
	} {
		if netip.MustParsePrefix(benign).Contains(addr) {
			return false
		}
	}
	return true
}

func isVersionLike(text string, pos int, token string) bool {
	lineStart := strings.LastIndexByte(text[:pos], '\n') + 1
	before := strings.ToLower(text[lineStart:pos])
	for _, word := range []string{"version", "release", "oid"} {
		if strings.Contains(before, word) {
			return true
		}
	}
	for _, prefix := range []string{"2.5.", "2.16.", "1.3.6.", "1.2.840."} {
		if strings.HasPrefix(token, prefix) {
			return true
		}
	}
	return false
}
