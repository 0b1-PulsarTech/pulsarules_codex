package secretlog

import "github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"

func secretArgs(args []syntax.Arg) []string {
	names := make([]string, 0, len(args))
	for _, arg := range args {
		names = append(names, secretNames(arg)...)
	}
	return names
}

func secretNames(arg syntax.Arg) []string {
	if len(arg.Inner) > 0 {
		return callNames(arg.Inner[0])
	}
	var names []string
	for _, name := range arg.Idents {
		if isSecretName(name) {
			names = append(names, name)
		}
	}
	return names
}

func callNames(call syntax.Call) []string {
	if !isSlogAttr(call) {
		return nil
	}
	names := secretArgs(call.Args)
	if len(call.Args) > 1 && len(call.Args[1].Inner) > 0 {
		return names
	}
	return append(names, secretKey(call)...)
}

func secretKey(call syntax.Call) []string {
	if len(call.Args) == 0 || !call.Args[0].HasStr || !isSecretName(call.Args[0].Str) {
		return nil
	}
	return []string{call.Args[0].Str}
}

func isSlogAttr(call syntax.Call) bool {
	if call.Package != "log/slog" {
		return false
	}
	switch call.Name {
	case "String", "Any", "Group", "Int", "Bool", "Int64", "Uint64", "Float64", "Duration", "Time":
		return true
	}
	return false
}
