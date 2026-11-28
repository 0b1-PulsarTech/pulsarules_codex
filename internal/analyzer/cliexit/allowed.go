package cliexit

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

func readAllowed(raw any) (map[int]bool, []string) {
	allowed := map[int]bool{}
	if raw == nil {
		return map[int]bool{0: true, 1: true, 2: true}, nil
	}
	items, ok := allowedItems(raw)
	if !ok {
		return allowed, []string{fmt.Sprintf(
			"invalid allowed value %#v: want a list, an integer or a comma-separated string", raw,
		)}
	}
	var problems []string
	for _, item := range items {
		code, valid := exitCode(item)
		if !valid {
			problems = append(problems, fmt.Sprintf(
				"invalid allowed entry %#v: want a whole-number exit code", item,
			))
			continue
		}
		allowed[code] = true
	}
	return allowed, problems
}

func allowedItems(raw any) ([]any, bool) {
	switch typed := raw.(type) {
	case []any:
		return typed, true
	case []int:
		return toAny(typed), true
	case []int64:
		return toAny(typed), true
	case []string:
		return toAny(typed), true
	case string:
		return commaItems(typed), true
	case int, int64, float64:
		return []any{typed}, true
	}
	return nil, false
}

func toAny[Item any](values []Item) []any {
	items := make([]any, 0, len(values))
	for _, value := range values {
		items = append(items, value)
	}
	return items
}

func commaItems(text string) []any {
	var items []any
	for part := range strings.SplitSeq(text, ",") {
		if trimmed := strings.TrimSpace(part); trimmed != "" {
			items = append(items, trimmed)
		}
	}
	return items
}

func exitCode(item any) (int, bool) {
	switch value := item.(type) {
	case int:
		return value, true
	case int64:
		return int(value), true
	case float64:
		if value != math.Trunc(value) || math.Abs(value) > math.MaxInt32 {
			return 0, false
		}
		return int(value), true
	case string:
		code, err := strconv.Atoi(strings.TrimSpace(value))
		return code, err == nil
	}
	return 0, false
}
