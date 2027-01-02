package ownedfile

import (
	"bytes"
	"errors"
	"fmt"
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/markdown"
)

type Region struct {
	Begin, End string
	skipsCode  bool
}

var ErrBrokenRegion = errors.New("project section markers are broken")

var ErrBrokenTrailer = fmt.Errorf("posture block: %w", ErrBrokenRegion)

type bounds struct{ start, from, to, stop int }

func (region Region) find(content []byte) (inner bounds, found bool, err error) {
	var code markdown.Code
	if region.skipsCode {
		code = quotedCode(content)
	}
	begins, ends, offset := 0, 0, 0
	for line := range bytes.SplitAfterSeq(content, []byte("\n")) {
		name := string(bytes.TrimRight(line, "\r\n"))
		if code.Certain(offset) {
			name = ""
		}
		switch name {
		case region.Begin:
			begins++
			inner.start, inner.from = offset, offset+len(line)
		case region.End:
			ends++
			inner.to, inner.stop = offset, offset+len(line)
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

func quotedCode(content []byte) markdown.Code {
	text := string(content)
	// A fence nobody closed runs to the end, and our block is appended after it.
	if markdown.CodeIn(".md", text+"\nx").Certain(len(text) + 1) {
		return markdown.Code{}
	}
	return markdown.CodeIn(".md", text)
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

func PostureRegion() Region {
	return Region{
		Begin: "<!-- pulsarules:posture begin -->", End: "<!-- pulsarules:posture end -->",
		skipsCode: true,
	}
}

func (region Region) Block(inside []byte) []byte {
	return slices.Concat([]byte(region.Begin+"\n"), inside, []byte(region.End+"\n"))
}

func (region Region) Append(content, block []byte) []byte {
	// One newline of our own, which Cut takes back whether or not the content ended in one.
	return slices.Concat(content, []byte("\n"), block)
}

func (region Region) Cut(content []byte) (rest, block []byte, err error) {
	var inner bounds
	var found bool
	inner, found, err = region.find(content)
	if !found {
		return content, nil, err
	}
	before, after := content[:inner.start], content[inner.stop:]
	shorter, isEnded := bytes.CutSuffix(before, []byte("\n"))
	if isEnded {
		shorter = bytes.TrimSuffix(shorter, []byte("\r"))
	}
	// With text after the block, the newline stays when dropping it would join two of its lines.
	if isEnded && (len(after) == 0 || bytes.HasSuffix(shorter, []byte("\n"))) {
		before = shorter
	}
	return slices.Concat(before, after), content[inner.start:inner.stop], nil
}

func (keep Keeping) cutTrailer(held *heldFile) (err error) {
	held.body = held.content
	if keep.Trailer == (Region{}) {
		return nil
	}
	held.body, held.trailer, err = keep.Trailer.Cut(held.content)
	// Broken markers in a file that is not ours are the user's business.
	if err != nil && markerAt(held.content) >= 0 {
		return ErrBrokenTrailer
	}
	if err != nil {
		held.body = held.content
	}
	return nil
}

func (keep Keeping) withTrailer(page []byte, held heldFile) []byte {
	if held.trailer == nil {
		return page
	}
	return keep.Trailer.Append(page, held.trailer)
}
