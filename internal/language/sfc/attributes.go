package sfc

import "strings"

type Attribute struct {
	Name, Value string
	Dynamic     bool
}

func Attributes(text string, element Element) []Attribute {
	end := element.End - 1
	from := element.Start + 1 + len(element.Name)
	if element.End <= element.Start || from > end || end > len(text) {
		return nil
	}
	scan := &markup{text: text, lower: asciiLower(text), listAttributes: true}
	scan.attributes(from, end)
	return scan.attrs
}

func (scan *markup) addAttribute(attr Attribute) {
	if scan.listAttributes {
		scan.attrs = append(scan.attrs, attr)
	}
}

func (scan *markup) shorthand(pos, end int) int {
	braces := skipBraces(scan.lower[:end], pos)
	if !braces.Closed {
		return end
	}
	scan.add(Fragment{Kind: Expression, Start: pos + 1, End: braces.End - 1})
	inner := strings.TrimSpace(scan.text[pos+1 : braces.End-1])
	if inner != "" && !strings.HasPrefix(inner, "...") {
		scan.addAttribute(Attribute{Name: inner, Dynamic: true})
	}
	return braces.End
}
