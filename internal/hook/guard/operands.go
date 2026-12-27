package guard

import (
	"slices"
	"strings"
)

type flagSpec struct {
	// valued holds the short flags with a value; the long ones carry how many values follow.
	valued string
	long   map[string]int
	// scripts and globs are the valued flags whose value is the pattern and a file glob.
	scripts, globs []string
	// sources are the long flags whose last value is a file the tool reads.
	sources []string
}

type flagUse struct {
	name, value string
	isAttached  bool
	// count is how many words after the flag belong to it when nothing is attached.
	count int
}

type parsedArgs struct {
	operands, named []string
	hasScript       bool
}

func (args parsedArgs) files() []string {
	rest := args.operands
	if !args.hasScript && len(rest) > 0 {
		rest = rest[1:]
	}
	return slices.Concat(rest, args.named)
}

func (spec flagSpec) parse(args []string) parsedArgs {
	var out parsedArgs
	for idx := 0; idx < len(args); idx++ {
		arg := args[idx]
		if arg == "--" {
			out.operands = append(out.operands, args[idx+1:]...)
			break
		}
		if len(arg) < 2 || arg[0] != '-' {
			if arg != "-" {
				out.operands = append(out.operands, arg)
			}
			continue
		}
		used := spec.split(arg)
		if used.count > 0 && !used.isAttached {
			idx = min(idx+used.count, len(args)-1)
			used.value = args[idx]
		}
		out.hasScript = out.hasScript || slices.Contains(spec.scripts, used.name)
		switch {
		case slices.Contains(spec.globs, used.name):
			if !strings.HasPrefix(used.value, "!") {
				out.named = append(out.named, used.value)
			}
		case slices.Contains(spec.sources, used.name):
			out.named = append(out.named, used.value)
		}
	}
	return out
}

func (spec flagSpec) split(arg string) flagUse {
	if strings.HasPrefix(arg, "--") {
		name, value, isAttached := strings.Cut(arg, "=")
		return flagUse{name: name, value: value, isAttached: isAttached, count: spec.long[name]}
	}
	// In a cluster such as `-rnA2` the first flag with a value takes the rest of the word.
	at := strings.IndexAny(arg[1:], spec.valued)
	if at < 0 {
		return flagUse{name: arg}
	}
	value := arg[at+2:]
	return flagUse{name: "-" + arg[at+1:at+2], value: value, isAttached: value != "", count: 1}
}

func operands(args []string) []string {
	return slices.DeleteFunc(slices.Clone(args), func(arg string) bool {
		return strings.HasPrefix(arg, "-")
	})
}

func withoutVerb(args []string) []string {
	if slices.Contains([]string{"e", "eval", "ea", "eval-all"}, first(args)) {
		return args[1:]
	}
	return args
}
