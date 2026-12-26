package nilguards

import (
	"slices"

	ts "github.com/odvcencio/gotreesitter"
)

type polarity string

const (
	present polarity = "present"
	absent  polarity = "absent"
)

func (run *scan) compared(cond *ts.Node, want polarity) []string {
	if cond == nil {
		return nil
	}
	switch cond.Type(run.lang) {
	case "identifier", kindAttribute:
		if want == present {
			return []string{cond.Text(run.source)}
		}
	case "parenthesized_expression":
		return run.compared(cond.NamedChild(0), want)
	case "not_operator":
		if want == absent {
			return run.compared(cond.NamedChild(0), present)
		}
	case kindBoolean:
		joins := map[polarity]string{present: "and", absent: "or"}
		if run.operator(cond) == joins[want] {
			return slices.Concat(
				run.compared(cond.NamedChild(0), want), run.compared(cond.NamedChild(1), want),
			)
		}
	case "comparison_operator":
		return run.none(cond, want)
	}
	return nil
}

func (run *scan) none(cond *ts.Node, want polarity) []string {
	if cond.NamedChildCount() != 2 || cond.NamedChild(1).Type(run.lang) != "none" {
		return nil
	}
	operators := map[polarity][]string{present: {"is not", "!="}, absent: {"is", "=="}}
	if !slices.Contains(operators[want], run.operator(cond)) {
		return nil
	}
	return []string{cond.NamedChild(0).Text(run.source)}
}
