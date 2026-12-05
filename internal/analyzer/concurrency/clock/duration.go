package clock

import (
	"strconv"
	"strings"
)

type durationStyle int

const (
	styleMillis durationStyle = iota
	styleSeconds
	styleGo
	styleDart
)

const (
	msPerNano   = 1e-6
	msPerMicro  = 1e-3
	msPerSecond = 1000
	msPerMinute = 60 * msPerSecond
	msPerHour   = 60 * msPerMinute
)

func parseNumber(text string) (float64, bool) {
	value, err := strconv.ParseFloat(strings.ReplaceAll(strings.TrimSpace(text), "_", ""), 64)
	return value, err == nil
}

func (style durationStyle) bareFactor() float64 {
	switch style {
	case styleSeconds:
		return msPerSecond
	case styleGo:
		return msPerNano
	}
	return 1
}

func (style durationStyle) millis(text string) (float64, bool) {
	switch style {
	case styleGo:
		return goMillis(text)
	case styleDart:
		return dartMillis(text)
	}
	value, ok := parseNumber(text)
	return value * style.bareFactor(), ok
}

func goUnit(name string) float64 {
	switch name {
	case "Nanosecond":
		return msPerNano
	case "Microsecond":
		return msPerMicro
	case "Millisecond":
		return 1
	case "Second":
		return msPerSecond
	case "Minute":
		return msPerMinute
	case "Hour":
		return msPerHour
	}
	return 0
}

func dartUnit(name string) float64 {
	const msPerDay = 24 * msPerHour
	switch name {
	case "microseconds":
		return msPerMicro
	case "milliseconds":
		return 1
	case "seconds":
		return msPerSecond
	case "minutes":
		return msPerMinute
	case "hours":
		return msPerHour
	case "days":
		return msPerDay
	}
	return 0
}

func goMillis(text string) (float64, bool) {
	total, units := 1.0, 0
	for part := range strings.SplitSeq(text, "*") {
		if value, ok := parseNumber(part); ok {
			total *= value
			continue
		}
		dot := strings.LastIndex(part, ".")
		factor := goUnit(strings.TrimSpace(part[dot+1:]))
		if dot < 0 || factor == 0 {
			return 0, false
		}
		total *= factor
		units++
	}
	return total, units == 1
}

func dartArgs(text string) (string, bool) {
	text = strings.TrimPrefix(strings.TrimPrefix(strings.TrimSpace(text), "const "), "new ")
	inner, ok := strings.CutPrefix(text, "Duration(")
	if !ok {
		return "", false
	}
	return strings.CutSuffix(inner, ")")
}

func dartMillis(text string) (float64, bool) {
	inner, ok := dartArgs(text)
	if !ok {
		return 0, false
	}
	total := 0.0
	for part := range strings.SplitSeq(inner, ",") {
		name, value, found := strings.Cut(part, ":")
		number, isNumber := parseNumber(value)
		factor := dartUnit(strings.TrimSpace(name))
		if !found || !isNumber || factor == 0 {
			return 0, false
		}
		total += number * factor
	}
	return total, true
}

func (style durationStyle) wrapperFactor(waitText string) float64 {
	inner, ok := dartArgs(waitText)
	if style != styleDart || !ok {
		return style.bareFactor()
	}
	name, _, _ := strings.Cut(inner, ":")
	if factor := dartUnit(strings.TrimSpace(name)); factor != 0 {
		return factor
	}
	return 1
}
