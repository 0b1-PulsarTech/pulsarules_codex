package eventlog

import (
	"slices"
	"strings"
)

type Finding struct {
	Rule   string
	Detail string
}

func ParseFindings(text string) []Finding {
	var order []string
	details := map[string][]string{}
	current := ""
	for line := range strings.Lines(text) {
		line = strings.TrimSpace(line)
		rule := ruleOf(line)
		switch {
		case rule != "" && strings.HasPrefix(line, "["):
			current = rule
		case rule != "":
			current = ""
			details[rule] = append(details[rule], inlineMessage(line))
		case current != "" && isDetailLine(line):
			details[current] = append(details[current], withoutPosition(line))
			continue
		default:
			continue
		}
		if !slices.Contains(order, rule) {
			order = append(order, rule)
		}
	}
	findings := make([]Finding, 0, len(order))
	for _, rule := range order {
		findings = append(findings, Finding{Rule: rule, Detail: strings.Join(details[rule], "\n")})
	}
	return findings
}

func isDetailLine(line string) bool {
	return line != "" && !strings.HasSuffix(line, ":") && !strings.HasPrefix(line, "hint: ") &&
		!strings.HasPrefix(line, "rule: ") && !strings.HasPrefix(line, "skill: ")
}

func inlineMessage(line string) string {
	if strings.HasPrefix(line, "gofmt: ") {
		return line
	}
	_, after, _ := strings.Cut(line, "] ")
	message, _, _ := strings.Cut(after, "; skill: ")
	return message
}

func withoutPosition(line string) string {
	head, rest, found := strings.Cut(line, " ")
	if !found {
		return line
	}
	_, number, hasColon := strings.Cut(head, ":")
	if hasColon && number != "" && strings.Trim(number, "0123456789") == "" {
		return rest
	}
	return line
}

func ruleOf(line string) string {
	switch {
	case strings.HasPrefix(line, "["):
		_, after, _ := strings.Cut(line, "] ")
		rule, _, found := strings.Cut(after, ": ")
		if found && isRuleID(rule) {
			return rule
		}
	case strings.HasPrefix(line, "gofmt: "):
		return "gofmt"
	default:
		_, after, _ := strings.Cut(line, " [")
		rule, _, found := strings.Cut(after, "] ")
		if found && isRuleID(rule) {
			return rule
		}
	}
	return ""
}

func isRuleID(text string) bool {
	return text != "" && strings.IndexFunc(text, func(char rune) bool {
		return (char < 'a' || char > 'z') && (char < '0' || char > '9') && char != '-'
	}) < 0
}
