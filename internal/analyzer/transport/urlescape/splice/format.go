package splice

import "strings"

func Format(format string, args []string) []Part {
	const flags = "+-# 0123456789.*[]"
	var parts []Part
	var literal strings.Builder
	next := 0
	for idx := 0; idx < len(format); idx++ {
		if format[idx] != '%' {
			literal.WriteByte(format[idx])
			continue
		}
		verb := idx + 1
		for verb < len(format) && strings.IndexByte(flags, format[verb]) >= 0 {
			verb++
		}
		if verb >= len(format) {
			literal.WriteString(format[idx:])
			break
		}
		idx = verb
		if format[verb] == '%' {
			literal.WriteByte('%')
			continue
		}
		parts = appendLiteral(parts, &literal)
		parts = append(parts, argPart(args, next, format[verb]))
		next++
	}
	return appendLiteral(parts, &literal)
}

func argPart(args []string, index int, verb byte) Part {
	const numeric = "dxXobeEfFgGcUt"
	part := Part{Expr: true, Safe: strings.IndexByte(numeric, verb) >= 0}
	if index < len(args) {
		part.Text = args[index]
	}
	return part
}
