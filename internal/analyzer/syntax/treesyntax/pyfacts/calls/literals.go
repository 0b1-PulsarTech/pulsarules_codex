package calls

import (
	"strconv"
	"strings"

	ts "github.com/odvcencio/gotreesitter"
)

func (run *scan) stringLiteral(node *ts.Node) (string, bool) {
	if node.Type(run.lang) != "string" {
		return "", false
	}
	text := run.text(node)
	body := strings.TrimLeft(text, "rRbBuUfF")
	if strings.ContainsAny(text[:len(text)-len(body)], "fF") {
		return "", false
	}
	for _, quote := range []string{`"""`, `'''`, `"`, `'`} {
		if inner, found := strings.CutPrefix(body, quote); found {
			return strings.CutSuffix(inner, quote)
		}
	}
	return "", false
}

func (run *scan) intLiteral(node *ts.Node) (int, bool) {
	const int32Bits = 32
	sign := 1
	node = run.unparen(node)
	if node.Type(run.lang) == "unary_operator" {
		operator := run.text(node)[:1]
		if operator != "-" && operator != "+" {
			return 0, false
		}
		if operator == "-" {
			sign = -1
		}
		node = run.unparen(node.ChildByFieldName("argument", run.lang))
	}
	if node == nil || node.Type(run.lang) != "integer" {
		return 0, false
	}
	value, err := strconv.ParseInt(run.text(node), 0, int32Bits)
	if err != nil {
		return 0, false
	}
	return sign * int(value), true
}

func (run *scan) unparen(node *ts.Node) *ts.Node {
	for node != nil && node.Type(run.lang) == "parenthesized_expression" &&
		node.NamedChildCount() == 1 {
		node = node.NamedChild(0)
	}
	return node
}

func (run *scan) textFacts(node *ts.Node) (lead, trail string, isText bool) {
	switch node.Type(run.lang) {
	case "string", "concatenated_string":
		lead, trail, _ = run.textEdges(node)
		return lead, trail, true
	default:
		return "", "", false
	}
}

func (run *scan) textEdges(node *ts.Node) (lead, trail string, interpolated bool) {
	var leadText, trailText strings.Builder
	for idx := range node.NamedChildCount() {
		child := node.NamedChild(idx)
		switch child.Type(run.lang) {
		case "string_start", "string_end":
			continue
		case "string":
			childLead, childTrail, childInterpolated := run.textEdges(child)
			if !interpolated {
				leadText.WriteString(childLead)
			}
			if childInterpolated {
				interpolated = true
				trailText.Reset()
				trailText.WriteString(childTrail)
			} else {
				trailText.WriteString(childLead)
			}
		case "interpolation":
			interpolated = true
			trailText.Reset()
		default:
			chunk := run.text(child)
			if !interpolated {
				leadText.WriteString(chunk)
			}
			trailText.WriteString(chunk)
		}
	}
	return leadText.String(), trailText.String(), interpolated
}

func (run *scan) isInterpolated(node *ts.Node) bool {
	switch node.Type(run.lang) {
	case "string", "concatenated_string":
		_, _, interpolated := run.textEdges(node)
		return interpolated
	case "parenthesized_expression":
		return run.isInterpolated(node.NamedChild(0))
	case kindCall:
		callee := node.ChildByFieldName(fieldFunction, run.lang)
		if callee == nil || callee.Type(run.lang) != kindAttribute {
			return false
		}
		_, _, isText := run.textFacts(callee.ChildByFieldName(fieldObject, run.lang))
		return isText && run.text(callee.ChildByFieldName(fieldAttr, run.lang)) == "format"
	case "binary_operator":
		return run.holdsText(node) && !run.isConstant(node)
	}
	return false
}

func (run *scan) holdsText(node *ts.Node) bool {
	if node.Type(run.lang) != "binary_operator" {
		_, _, isText := run.textFacts(node)
		return isText
	}
	return run.holdsText(node.NamedChild(0)) || run.holdsText(node.NamedChild(1))
}

func (run *scan) isConstant(node *ts.Node) bool {
	switch node.Type(run.lang) {
	case "string", "concatenated_string":
		return !run.isInterpolated(node)
	case kindIdent:
		return run.text(node) == strings.ToUpper(run.text(node))
	case "integer", "float":
		return true
	case "binary_operator":
		return run.isConstant(node.NamedChild(0)) && run.isConstant(node.NamedChild(1))
	}
	return false
}
