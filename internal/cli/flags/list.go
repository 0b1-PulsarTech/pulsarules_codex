package flags

import "strings"

type CommaList struct {
	target *[]string
}

func NewCommaList(target *[]string) *CommaList { return &CommaList{target: target} }

func (list *CommaList) String() string {
	if list == nil || list.target == nil {
		return ""
	}
	return strings.Join(*list.target, ",")
}

type GivenList struct {
	*CommaList
	given *bool
}

func NewGivenList(target *[]string, given *bool) GivenList {
	return GivenList{CommaList: NewCommaList(target), given: given}
}

func (list GivenList) Set(raw string) error {
	// An empty value is given and empty, which the list alone cannot tell from absent.
	*list.given = true
	return list.CommaList.Set(raw)
}

func (list *CommaList) Set(raw string) error {
	// Last-wins: a repeated flag replaces the whole list, never extends it.
	*list.target = nil
	for part := range strings.SplitSeq(raw, ",") {
		if name := strings.TrimSpace(part); name != "" {
			*list.target = append(*list.target, name)
		}
	}
	// "" means not given, but a blank value such as " " is given and empty.
	if raw != "" && *list.target == nil {
		*list.target = []string{}
	}
	return nil
}
