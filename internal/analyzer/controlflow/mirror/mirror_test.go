package mirror

import (
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func name(text string) syntax.Part { return syntax.Part{Kind: syntax.PartName, Text: text} }

func literal(kind, text string) syntax.Part {
	return syntax.Part{Kind: syntax.PartLiteral, Name: kind, Text: text}
}

func text(value string) syntax.Part { return literal("string", `"`+value+`"`) }

func number(value string) syntax.Part { return literal("int", value) }

func member(owner syntax.Part, field string) syntax.Part {
	return syntax.Part{
		Kind: syntax.PartMember, Name: field,
		Text: owner.Text + "." + field, Parts: []syntax.Part{owner},
	}
}

func index(container, key syntax.Part) syntax.Part {
	return syntax.Part{
		Kind: syntax.PartIndex, Text: container.Text + "[" + key.Text + "]",
		Parts: []syntax.Part{container, key},
	}
}

func call(callee syntax.Part, arguments ...syntax.Part) syntax.Part {
	written := make([]string, 0, len(arguments))
	for _, argument := range arguments {
		written = append(written, argument.Text)
	}
	return syntax.Part{
		Kind: syntax.PartCall, Text: callee.Text + "(" + strings.Join(written, ", ") + ")",
		Parts: append([]syntax.Part{callee}, arguments...),
	}
}

func set(target, value syntax.Part) syntax.Part {
	return syntax.Part{
		Kind: syntax.PartAssign, Name: "=", Text: target.Text + " = " + value.Text,
		Parts: []syntax.Part{target, value},
	}
}

func appendTo(target syntax.Part, items ...syntax.Part) syntax.Part {
	return set(target, call(name("append"), append([]syntax.Part{target}, items...)...))
}

func step(target syntax.Part) syntax.Part {
	return syntax.Part{
		Kind: syntax.PartStep, Name: "++", Text: target.Text + "++", Parts: []syntax.Part{target},
	}
}

func send(channel, value syntax.Part) syntax.Part {
	return syntax.Part{
		Kind: syntax.PartSend, Text: channel.Text + " <- " + value.Text,
		Parts: []syntax.Part{channel, value},
	}
}
