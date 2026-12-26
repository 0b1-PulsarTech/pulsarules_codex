package sfc

import "strings"

type Attribute struct {
	Name, Value string
	Dynamic     bool
}

func Attributes(text string, element Element) []Attribute {
	if element.End <= element.Start || element.Start < 0 || element.End > len(text) {
		return nil
	}
	segment := text[element.Start:element.End]
	from := 1 + len(element.Name)
	end := len(segment) - 1
	if from > end {
		return nil
	}
	scan := &markup{text: segment, lower: asciiLower(segment), listAttributes: true}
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
