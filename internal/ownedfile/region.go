package ownedfile

import (
	"bytes"
	"errors"
	"slices"
)

type Region struct{ Begin, End string }

var ErrBrokenRegion = errors.New("project section markers are broken")

type bounds struct{ from, to int }

func (region Region) find(content []byte) (inner bounds, found bool, err error) {
	begins, ends, offset := 0, 0, 0
	for line := range bytes.SplitAfterSeq(content, []byte("\n")) {
		switch string(bytes.TrimRight(line, "\r\n")) {
		case region.Begin:
			begins++
			inner.from = offset + len(line)
		case region.End:
			ends++
			inner.to = offset
		}
		offset += len(line)
	}
	if begins == 0 && ends == 0 {
		return bounds{}, false, nil
	}
	if begins != 1 || ends != 1 || inner.to < inner.from {
		return bounds{}, false, ErrBrokenRegion
	}
	return inner, true, nil
}

func (region Region) Inside(content []byte) (inside []byte, found bool, err error) {
	var inner bounds
	inner, found, err = region.find(content)
	if !found {
		return nil, false, err
	}
	return content[inner.from:inner.to], true, nil
}

func (region Region) Replace(content, inside []byte) ([]byte, error) {
	inner, found, _ := region.find(content)
	if !found {
		return nil, ErrBrokenRegion
	}
	if len(inside) > 0 && !bytes.HasSuffix(inside, []byte("\n")) {
		inside = append(slices.Clip(inside), '\n')
	}
	replaced := slices.Concat(content[:inner.from], inside, content[inner.to:])
	// An inside that holds a marker line would leave a page no later run can read.
	if _, _, err := region.find(replaced); err != nil {
		return nil, err
	}
	return replaced, nil
}

func (region Region) Only(content []byte) bool {
	inner, found, _ := region.find(content)
	return found &&
		string(bytes.TrimRight(content[:inner.from], "\r\n")) == region.Begin &&
		string(bytes.TrimRight(content[inner.to:], "\r\n")) == region.End
}
