package agentfiles

import (
	"bytes"
	"path"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
)

const GitignoreID = ID + "/gitignore"

func gitignoreFindings(ctx *pass.Context, tracked []string, allow pass.Globs) []finding.Finding {
	if ctx.Sources == nil {
		return nil
	}
	reporter := finding.NewReporter(GitignoreID, finding.SeverityWarning, finding.CatProject)
	var findings []finding.Finding
	for _, file := range tracked {
		if path.Base(file) != ".gitignore" || allow.Match(file) {
			continue
		}
		content, ok := ctx.Sources.Read(file)
		if !ok {
			continue
		}
		for idx, line := range bytes.Split(content, []byte("\n")) {
			name, found := agentNameIn(string(line))
			if !found {
				continue
			}
			findings = append(findings, reporter.At(
				file,
				idx+1,
				"a tracked .gitignore lists an AI tooling path: "+strings.TrimSpace(string(line)),
				gitignoreAdvice(name),
			))
		}
	}
	return findings
}

func gitignoreAdvice(name string) string {
	const allowHint = "or list the file under the allow param"
	if installExcludes(name) {
		return "remove the line; `pulsarules install` writes " + name +
			" to .git/info/exclude, " + allowHint
	}
	return "remove the line; `pulsarules install` does not write " + name +
		" to .git/info/exclude, so ignore it there yourself, " + allowHint
}

func agentNameIn(line string) (string, bool) {
	line = strings.ToLower(strings.TrimSpace(line))
	if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, "!") {
		return "", false
	}
	for segment := range strings.SplitSeq(line, "/") {
		if name := strings.Trim(segment, "*"); isAgentName(name) {
			return name, true
		}
	}
	return "", false
}
