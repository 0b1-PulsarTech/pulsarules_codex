package urlescape

import (
	"fmt"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/transport/urlescape/splice"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

const ID = "url-path-escape"

const needs = syntax.CapCalls | syntax.CapResults | syntax.CapConstants | syntax.CapShapes

type Analyzer struct {
	reporter finding.Reporter
}

func NewAnalyzer() *Analyzer {
	return &Analyzer{
		reporter: finding.NewReporter(ID, finding.SeverityWarning, finding.CatAST),
	}
}

type hit struct {
	line int
	text string
}

func (analyzer *Analyzer) Analyze(ctx *pass.Context) []finding.Finding {
	support := ctx.TestSupport(ID)
	return ctx.EachUnit(needs, func(fc pass.FileChange, file *syntax.File) []finding.Finding {
		fc = fc.WithTestSupport(support)
		vocab, ok := vocabulary(file.Language)
		if fc.IsTest || fc.Generated || !ok {
			return nil
		}
		var findings []finding.Finding
		for _, spot := range hitsOf(file, vocab) {
			findings = append(findings, analyzer.reporter.At(
				fc.Path,
				spot.line,
				fmt.Sprintf("%s is spliced into a URL path without escaping", spot.text),
				"escape the segment (url.PathEscape, encodeURIComponent, quote, Uri.encodeComponent) "+
					"or build the path from segments",
			))
		}
		return findings
	})
}

func hitsOf(file *syntax.File, vocab words) []hit {
	scope := newScope(file)
	var found []hit
	seen := map[hit]bool{}
	for _, call := range slices.Concat(file.Calls, file.Constructions) {
		for _, part := range vocab.unescaped(call, scope) {
			spot := hit{line: call.Line, text: part.Text}
			if !seen[spot] {
				seen[spot] = true
				found = append(found, spot)
			}
		}
	}
	return found
}

func (vocab words) unescaped(call syntax.Call, scope valueScope) []splice.Part {
	parts, start, ok := vocab.urlParts(call)
	if !ok || notWeb(call, parts) {
		return nil
	}
	return splice.Unescaped(parts, start, scope.exemptAt(call.Line))
}

func (vocab words) urlParts(call syntax.Call) ([]splice.Part, splice.Start, bool) {
	for _, entry := range vocab.sinks {
		if arg, ok := entry.argument(call); ok {
			return vocab.partsOf(arg), entry.start, true
		}
	}
	format, hasFormat := formatOf(call, vocab.format)
	if hasFormat && strings.Contains(format.Str, "://") {
		return vocab.formatParts(call), splice.FromURL, true
	}
	return nil, splice.FromURL, false
}

func (entry sink) matches(call syntax.Call) bool {
	if entry.callee == anyType {
		return len(call.Keys) > 0
	}
	if entry.callee == "" || call.Package != entry.library || call.Name != entry.callee {
		return false
	}
	if entry.holder != "" {
		return call.Receiver == entry.holder
	}
	return entry.library != "" || call.Receiver == ""
}

func (entry sink) argument(call syntax.Call) (syntax.Arg, bool) {
	if !entry.matches(call) {
		return syntax.Arg{}, false
	}
	var positional []syntax.Arg
	for idx, arg := range call.Args {
		key := keyOf(call, idx)
		if entry.key != "" && key == entry.key {
			return arg, true
		}
		if key == "" || key == "*" {
			positional = append(positional, arg)
		}
	}
	if entry.arg == keyOnly || entry.arg >= len(positional) {
		return syntax.Arg{}, false
	}
	return positional[entry.arg], true
}

func keyOf(call syntax.Call, idx int) string {
	if call.Args[idx].Key != "" || len(call.Keys) != len(call.Args) {
		return call.Args[idx].Key
	}
	return call.Keys[idx]
}

func formatOf(call syntax.Call, entry sink) (syntax.Arg, bool) {
	if !entry.matches(call) || len(call.Args) == 0 || !call.Args[0].HasStr {
		return syntax.Arg{}, false
	}
	return call.Args[0], true
}

func (vocab words) partsOf(arg syntax.Arg) []splice.Part {
	for _, inner := range arg.Inner {
		if _, ok := formatOf(inner, vocab.format); ok {
			return vocab.formatParts(inner)
		}
	}
	return splice.Parse(arg.Text, vocab.dialect)
}

func (vocab words) formatParts(call syntax.Call) []splice.Part {
	args := make([]string, 0, len(call.Args))
	for _, arg := range call.Args[1:] {
		args = append(args, arg.Text)
	}
	return splice.Format(call.Args[0].Str, args)
}

func Describe() pass.Descriptor {
	return pass.Descriptor{
		ID: ID, Rule: "http-clients", Needs: needs,
		Schema:   pass.TestSupportSchema(),
		Summary:  "a value spliced into a URL path without an escape call",
		Severity: "warning",
		Languages: []language.ID{
			language.Go, language.Python, language.TypeScript, language.JavaScript,
			language.Svelte, language.Dart,
		},
	}
}
