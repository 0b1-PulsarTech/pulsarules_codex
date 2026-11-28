package effectassign

import "strings"

func blank(script string) (string, int) {
	// Markers and quotes stay so the body checks still see that a comment or string was there.
	out := []byte(script)
	for idx := 0; idx < len(out); {
		switch {
		case strings.HasPrefix(script[idx:], "//"):
			idx = wipe(out, idx+2, 0, func(at int) (int, bool) {
				return at, script[at] == '\n'
			})
		case strings.HasPrefix(script[idx:], "/*"):
			idx = wipe(out, idx+2, 0, func(at int) (int, bool) {
				return at + 2, strings.HasPrefix(script[at:], "*/")
			})
		case script[idx] == '\'' || script[idx] == '"':
			quote := script[idx]
			idx = wipe(out, idx+1, '\\', func(at int) (int, bool) {
				return at + 1, script[at] == quote || script[at] == '\n'
			})
		case script[idx] == '`':
			idx = wipe(out, idx+1, '\\', func(at int) (int, bool) {
				return at + 1, script[at] == '`'
			})
		default:
			idx++
		}
	}
	return string(out), len(script)
}

func wipe(out []byte, from int, escape byte, closes func(int) (int, bool)) int {
	for at := from; at < len(out); at++ {
		if out[at] == escape && at+1 < len(out) {
			blankByte(out, at)
			at++
			blankByte(out, at)
			continue
		}
		if next, done := closes(at); done {
			return max(next, at+1)
		}
		blankByte(out, at)
	}
	return len(out)
}

func blankByte(out []byte, at int) {
	if out[at] != '\n' {
		out[at] = ' '
	}
}
