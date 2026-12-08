package splice

import "strings"

type Start int

const (
	FromURL Start = iota
	FromPath
)

type zone int

const (
	zoneStart zone = iota
	zoneAuthority
	zoneBase
	zonePath
	zoneQuery
)

func Unescaped(parts []Part, start Start, skip func(Part) bool) []Part {
	current := zoneStart
	if start == FromPath {
		current = zoneBase
	}
	var found []Part
	for _, part := range parts {
		switch {
		case current == zoneQuery:
			return found
		case !part.Expr:
			current = advance(current, part.Text)
		case current == zoneStart:
			current = zoneBase
		case current == zonePath && !part.Safe && !skip(part):
			found = append(found, part)
		}
	}
	return found
}

func advance(current zone, text string) zone {
	for text != "" {
		switch current {
		case zoneStart:
			current, text = enterURL(text)
		case zoneAuthority, zoneBase:
			slash := strings.IndexByte(text, '/')
			if slash < 0 {
				return current
			}
			current, text = zonePath, text[slash:]
		case zonePath:
			if strings.ContainsAny(text, "?#") {
				return zoneQuery
			}
			return current
		default:
			return current
		}
	}
	return current
}

func enterURL(text string) (zone, string) {
	if _, host, found := strings.Cut(text, "://"); found {
		return zoneAuthority, host
	}
	return zonePath, text
}
