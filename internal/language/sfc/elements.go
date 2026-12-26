package sfc

type Element struct {
	Name  string
	Start int
	End   int
}

func Elements(text string) []Element {
	scan := &markup{text: text, lower: asciiLower(text), listElements: true}
	_ = scan.run()
	return scan.elements
}

func (scan *markup) noteElement(name string, end int) {
	if scan.listElements {
		scan.elements = append(scan.elements, Element{Name: name, Start: scan.pos, End: end})
	}
}
