package jsondoc

import (
	"bytes"
	"encoding/json"
	"fmt"
	"slices"
)

type list struct {
	root    node
	array   node
	hasKey  bool
	isBlank bool
	entries []string
}

func readList(raw []byte, key string) (found list, err error) {
	if found.root, found.isBlank, err = object(raw); err != nil {
		return found, err
	}
	for _, member := range found.root.items {
		if member.key != key {
			continue
		}
		if found.hasKey {
			return found, fmt.Errorf("%w: %q appears twice", ErrUnparseable, key)
		}
		found.hasKey, found.array = true, member.value
	}
	if !found.hasKey {
		return found, nil
	}
	text := raw[found.array.start:found.array.end]
	for _, element := range found.array.items {
		if element.value.kind != '"' {
			break
		}
		var entry string
		if err = json.Unmarshal(raw[element.value.start:element.value.end], &entry); err != nil {
			return found, fmt.Errorf("%w: %q: %w", ErrUnparseable, key, err)
		}
		found.entries = append(found.entries, entry)
	}
	if text[0] != '[' || len(found.entries) != len(found.array.items) {
		return found, fmt.Errorf("%w: %q is not a list of strings", ErrUnparseable, key)
	}
	return found, nil
}

func ListEntries(raw []byte, key string) (entries []string, hasKey bool, err error) {
	var found list
	found, err = readList(raw, key)
	if err != nil {
		return nil, false, err
	}
	return found.entries, found.hasKey, nil
}

func AddListEntry(raw []byte, key, entry string) ([]byte, error) {
	found, err := readList(raw, key)
	if err != nil {
		return nil, err
	}
	if slices.Contains(found.entries, entry) {
		return raw, nil
	}
	quoted, err := json.Marshal(entry)
	if err != nil {
		return nil, fmt.Errorf("marshal %s: %w", key, err)
	}
	if found.hasKey {
		return appendItem(raw, found.array, string(quoted)), nil
	}
	name, err := json.Marshal(key)
	if err != nil {
		return nil, fmt.Errorf("marshal %s: %w", key, err)
	}
	member := string(name) + ": [" + string(quoted) + "]"
	// Each shape is told apart on removal, so the file goes back to the bytes it had.
	switch {
	case raw == nil:
		return []byte("{ " + member + " }\n"), nil
	case found.isBlank:
		return slices.Concat(raw, []byte("{ "+member+" }")), nil
	}
	return appendItem(raw, found.root, member), nil
}

func appendItem(raw []byte, into node, text string) []byte {
	if len(into.items) == 0 {
		at := into.start + 1
		return splice(raw, at, at, lead(raw, into)+text)
	}
	last := into.items[len(into.items)-1]
	after, comma, trailing := last.value.end, ",", ""
	if last.comma >= 0 {
		after, comma, trailing = last.comma+1, "", ","
	}
	if !bytes.Contains(raw[into.start:into.items[0].start], []byte("\n")) {
		return splice(raw, after, after, comma+" "+text+trailing)
	}
	at := endOfLine(raw, after)
	line := raw[bytes.LastIndexByte(raw[:last.start], '\n')+1 : last.start]
	indent := line[:len(line)-len(bytes.TrimLeft(line, " \t"))]
	added := splice(raw, at, at, newline(raw)+string(indent)+text+trailing)
	return splice(added, after, after, comma)
}

func lead(raw []byte, into node) string {
	switch {
	case into.kind == '[':
		// The space sets a list of the user's apart from one we made, whose key goes on removal.
		return " "
	case bytes.Contains(raw[into.start:into.end], []byte("\n")):
		return newline(raw) + "  "
	default:
		return ""
	}
}

func newline(raw []byte) string {
	if bytes.Contains(raw, []byte("\r\n")) {
		return "\r\n"
	}
	return "\n"
}

func endOfLine(raw []byte, from int) int {
	scan := &scanner{raw: raw, at: from}
	for {
		switch {
		case scan.next() == '\n':
			return from + len(bytes.TrimRight(raw[from:scan.at], "\r"))
		case bytes.IndexByte([]byte(" \t\r"), scan.next()) >= 0:
			scan.at++
		// A newline inside a comment is the user's text, so the line ends after the comment.
		case !scan.comment():
			return from
		}
	}
}

func splice(raw []byte, from, to int, text string) []byte {
	return slices.Concat(raw[:from], []byte(text), raw[to:])
}
