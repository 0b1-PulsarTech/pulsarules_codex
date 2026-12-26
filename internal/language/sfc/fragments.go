package sfc

import "strings"

type FragmentKind string

const (
	Expression FragmentKind = "expression"
	AttrText   FragmentKind = "attribute text"
)

type Fragment struct {
	Kind       FragmentKind
	Attr       string
	Start, End int
}

func Fragments(text string) []Fragment {
	scan := &markup{text: text, lower: asciiLower(text), collect: true}
	_ = scan.run()
	return scan.fragments
}

func (scan *markup) add(fragment Fragment) {
	if scan.collect && fragment.End > fragment.Start {
		scan.fragments = append(scan.fragments, fragment)
	}
}

func (scan *markup) attributes(from, end int) {
	if (!scan.collect && !scan.listAttributes) || scan.plain {
		return
	}
	for pos := from; pos < end; {
		pos = scan.attribute(pos, end)
	}
}

func (scan *markup) attribute(pos, end int) int {
	pos = skipBlanks(scan.lower, pos, end)
	if pos >= end {
		return end
	}
	if scan.lower[pos] == '{' {
		return scan.shorthand(pos, end)
	}
	nameEnd := pos
	for nameEnd < end && strings.IndexByte("= \t\r\n/", scan.lower[nameEnd]) < 0 {
		nameEnd++
	}
	if nameEnd == pos {
		return pos + 1
	}
	name := scan.text[pos:nameEnd]
	pos = skipBlanks(scan.lower, nameEnd, end)
	if pos >= end || scan.lower[pos] != '=' {
		scan.addAttribute(Attribute{Name: name})
		return pos
	}
	pos = skipBlanks(scan.lower, pos+1, end)
	if pos >= end {
		return end
	}
	switch scan.lower[pos] {
	case '"', '\'':
		return scan.quoted(name, pos, end)
	case '{':
		return scan.attrExpression(name, pos, end)
	}
	start := pos
	for pos < end && strings.IndexByte(blanks+"/", scan.lower[pos]) < 0 {
		pos++
	}
	scan.addAttribute(Attribute{Name: name, Value: scan.text[start:pos]})
	return pos
}

func (scan *markup) attrExpression(name string, pos, end int) int {
	braces := skipBraces(scan.lower[:end], pos)
	if !braces.Closed {
		return end
	}
	scan.add(Fragment{Kind: Expression, Start: pos + 1, End: braces.End - 1})
	scan.addAttribute(Attribute{Name: name, Dynamic: true})
	return braces.End
}

func (scan *markup) quoted(name string, open, end int) int {
	stop := strings.IndexByte(scan.lower[open+1:end], scan.lower[open])
	if stop < 0 {
		return end
	}
	stop += open + 1
	dynamic := false
	textFrom := open + 1
	for pos := open + 1; pos < stop; pos++ {
		if scan.lower[pos] != '{' {
			continue
		}
		braces := skipBraces(scan.lower[:stop], pos)
		if !braces.Closed {
			break
		}
		dynamic = true
		scan.add(Fragment{Kind: AttrText, Attr: name, Start: textFrom, End: pos})
		scan.add(Fragment{Kind: Expression, Attr: name, Start: pos + 1, End: braces.End - 1})
		textFrom = braces.End
		pos = braces.End - 1
	}
	scan.add(Fragment{Kind: AttrText, Attr: name, Start: textFrom, End: stop})
	scan.addAttribute(Attribute{
		Name: name, Value: scan.text[open+1 : stop], Dynamic: dynamic,
	})
	return stop + 1
}

func skipBlanks(lower string, pos, end int) int {
	for pos < end && strings.IndexByte(blanks, lower[pos]) >= 0 {
		pos++
	}
	return pos
}
