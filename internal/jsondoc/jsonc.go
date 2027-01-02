package jsondoc

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
)

type node struct {
	start, end int
	kind       byte
	items      []item
}

type item struct {
	key   string
	start int
	value node
	// comma is the offset of the comma after the value, or -1.
	comma int
}

type scanner struct {
	raw   []byte
	at    int
	isCut bool // the text ended inside a line comment
}

func (scan *scanner) skip() {
	for {
		rest := scan.raw[scan.at:]
		scan.at += len(rest) - len(bytes.TrimLeft(rest, " \t\r\n"))
		if !scan.comment() {
			return
		}
	}
}

func (scan *scanner) comment() bool {
	switch rest := scan.raw[scan.at:]; {
	case bytes.HasPrefix(rest, []byte("//")):
		length := bytes.IndexByte(rest, '\n')
		if scan.isCut = length < 0; scan.isCut {
			length = len(rest)
		}
		scan.at += length
	case bytes.HasPrefix(rest, []byte("/*")):
		length := bytes.Index(rest[2:], []byte("*/"))
		if length < 0 {
			return false
		}
		scan.at += len("/*") + length + len("*/")
	default:
		return false
	}
	return true
}

func (scan *scanner) next() byte {
	if scan.at >= len(scan.raw) {
		return 0
	}
	return scan.raw[scan.at]
}

func (scan *scanner) value() (node, error) {
	found := node{start: scan.at, kind: scan.next()}
	var err error
	switch found.kind {
	case '{', '[':
		found.items, err = scan.items(found.kind)
	case '"':
		_, err = scan.text()
	default:
		length := bytes.IndexAny(scan.raw[scan.at:], " \t\r\n,]}/")
		if length < 0 {
			length = len(scan.raw) - scan.at
		}
		scan.at += length
		if !json.Valid(scan.raw[found.start:scan.at]) {
			err = errors.New("no value")
		}
	}
	found.end = scan.at
	return found, err
}

func (scan *scanner) text() (string, error) {
	start := scan.at
	for scan.at++; scan.at < len(scan.raw); scan.at++ {
		switch scan.raw[scan.at] {
		case '\\':
			scan.at++
		case '"':
			scan.at++
			var decoded string
			if err := json.Unmarshal(scan.raw[start:scan.at], &decoded); err != nil {
				return "", fmt.Errorf("read string: %w", err)
			}
			return decoded, nil
		}
	}
	return "", errors.New("string is not closed")
}

func (scan *scanner) items(open byte) (items []item, err error) {
	closer := byte(']')
	if open == '{' {
		closer = '}'
	}
	scan.at++
	for {
		scan.skip()
		if scan.next() == closer {
			scan.at++
			return items, nil
		}
		if len(items) > 0 && items[len(items)-1].comma < 0 {
			return nil, errors.New("missing comma or end of list")
		}
		found := item{start: scan.at, comma: -1}
		if open == '{' {
			if found.key, err = scan.key(); err != nil {
				return nil, err
			}
		}
		if found.value, err = scan.value(); err != nil {
			return nil, err
		}
		scan.skip()
		if scan.next() == ',' {
			found.comma = scan.at
			scan.at++
		}
		items = append(items, found)
	}
}

func (scan *scanner) key() (string, error) {
	if scan.next() != '"' {
		return "", errors.New("member has no name")
	}
	name, err := scan.text()
	if err != nil {
		return "", err
	}
	scan.skip()
	if scan.next() != ':' {
		return "", errors.New("member has no colon")
	}
	scan.at++
	scan.skip()
	return name, nil
}

func object(raw []byte) (root node, isBlank bool, err error) {
	scan := &scanner{raw: raw}
	if bytes.HasPrefix(raw, []byte("\ufeff")) {
		scan.at = len("\ufeff")
	}
	scan.skip()
	if scan.isCut {
		return root, false, fmt.Errorf("%w: a comment with no line after it", ErrUnparseable)
	}
	if scan.at == len(raw) {
		return root, true, nil
	}
	if scan.next() != '{' {
		return root, false, fmt.Errorf("%w: not an object", ErrUnparseable)
	}
	if root, err = scan.value(); err != nil {
		return root, false, fmt.Errorf("%w: at byte %d: %w", ErrUnparseable, scan.at, err)
	}
	scan.skip()
	if scan.at != len(raw) {
		return root, false, fmt.Errorf("%w: text after the object", ErrUnparseable)
	}
	return root, false, nil
}
