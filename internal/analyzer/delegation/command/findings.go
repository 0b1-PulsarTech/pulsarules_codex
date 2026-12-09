package command

import (
	"cmp"
	"path/filepath"
	"strconv"
	"strings"
	"unicode"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/printable"
)

type reports struct {
	id   string
	rule string
}

func (rep reports) named(sub string, severity finding.Severity) finding.Reporter {
	return finding.NewReporter(rep.id+"/"+sub, severity, finding.CatSyntax)
}

func (rep reports) plain(sub string, severity finding.Severity, message string) finding.Finding {
	room := lineRoom(rep.id + "/" + sub)
	return rep.named(sub, severity).New(printable.Head(message, room))
}

func (rep reports) config(message string) finding.Finding {
	return rep.plain("config", finding.SeverityError, message)
}

func (rep reports) unavailable(name string) finding.Finding {
	return rep.plain(
		"unavailable", finding.SeverityInfo, name+" not found on PATH; "+rep.id+" was skipped",
	)
}

func (rep reports) skipped(reason string) finding.Finding {
	return rep.plain("unavailable", finding.SeverityInfo, reason+"; "+rep.id+" was skipped")
}

func (rep reports) notice(message string) finding.Finding {
	return rep.plain("unavailable", finding.SeverityInfo, message)
}

func (rep reports) timeout(name string) finding.Finding {
	message := name + " timed out after " + commandTimeout.String()
	return rep.plain("timeout", finding.SeverityError, message)
}

func (rep reports) failed(reason, stderr string) finding.Finding {
	const maxReasonBytes = 512

	reason = printable.Head(reason, maxReasonBytes)
	message := reason
	room := lineRoom(rep.id+"/failed") - len(printable.Line(reason)) - len(": ")
	if tail := stderrTail(stderr, room); tail != "" {
		message += ": " + tail
	}
	return rep.plain("failed", finding.SeverityError, message)
}

func (rep reports) diagnostic(item diagnostic, rel string) finding.Finding {
	const arrowFrameBytes = 8

	code, suffix := item.code, ""
	if !validCode(code) {
		code = "diagnostic"
		if item.code != "" {
			suffix = codeSuffix(item.code)
		}
	}
	line := item.line
	room, keep := locationRoom(rel, line)
	if !keep {
		rel, line, room = "", 0, 0
	}
	room = lineRoom(rep.id+"/"+code) - room - len(suffix)
	hit := rep.named(code, item.severity).At(
		rel, line, printable.Head(item.message, room)+suffix,
		printable.Head(item.suggestion, maxLineBytes-arrowFrameBytes),
	)
	hit.RuleID = rep.rule
	return hit
}

func validCode(code string) bool {
	if code == "" || len(code) > maxCodeBytes {
		return false
	}
	return strings.IndexFunc(code, func(char rune) bool {
		return (char < 'a' || char > 'z') && (char < '0' || char > '9') && char != '_'
	}) < 0
}

func stderrTail(stderr string, limit int) string {
	text := strings.Map(shown, strings.ToValidUTF8(strings.TrimSpace(stderr), "?"))
	return printable.Tail(text, limit)
}

func shown(char rune) rune {
	if unicode.IsControl(char) && char != '\n' && char != '\t' {
		return ' '
	}
	return char
}

func gate(entries []pass.DelegatedCommand) ([]pass.DelegatedCommand, []finding.Finding) {
	runnable := make([]pass.DelegatedCommand, 0, len(entries))
	var fault string
	for _, entry := range entries {
		if entry.Trust.IsRunnable() {
			runnable = append(runnable, entry)
			continue
		}
		fault = cmp.Or(fault, entry.TrustFault)
	}
	held := len(entries) - len(runnable)
	if held == 0 {
		return runnable, nil
	}
	message := strconv.Itoa(held) + " delegated command(s) from the project file are not trusted" +
		" (new or changed) and did not run; review them with `pulsarules_cli trust`," +
		" then grant them with `pulsarules_cli trust --apply`"
	if fault != "" {
		message = strconv.Itoa(held) + " delegated command(s) from the project file did not run: " +
			fault + "; fix it, then check them with `pulsarules_cli trust`" +
			" and grant them with `pulsarules_cli trust --apply`"
	}
	rep := reports{id: ID}
	return runnable, []finding.Finding{rep.plain("untrusted", finding.SeverityWarning, message)}
}

func relativeTo(root, base, file string) (string, bool) {
	if !filepath.IsAbs(file) {
		file = filepath.Join(base, file)
	}
	rel, err := filepath.Rel(root, file)
	if err != nil || !filepath.IsLocal(rel) {
		return "", false
	}
	return filepath.ToSlash(rel), true
}

func stampTool(tool string, found []finding.Finding) []finding.Finding {
	for index := range found {
		found[index].Tool = tool
	}
	return found
}

func atLeast(found []diagnostic, floor finding.Severity) (kept []diagnostic, hidden int) {
	if floor == finding.SeverityInfo {
		return found, 0
	}
	for _, item := range found {
		if item.severity < floor {
			hidden++
			continue
		}
		kept = append(kept, item)
	}
	return kept, hidden
}
