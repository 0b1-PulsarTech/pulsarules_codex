package clone

import (
	"path"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language/lexer"
)

func unitOf(file *syntax.File) string {
	if file.Language == language.Go {
		return path.Dir(file.Path)
	}
	return file.Path
}

func isCandidate(file *syntax.File, fn syntax.Function, cfg settings) bool {
	if fn.Fingerprint == "" || fn.Override || fn.Class != "" ||
		fn.Statements < cfg.minStatements {
		return false
	}
	switch fn.Kind {
	case syntax.FuncMethod, syntax.FuncAccessor, syntax.FuncConstructor:
		return false
	}
	if file.Language == language.Go {
		if fn.Kind != syntax.FuncFunction {
			return false
		}
	} else if !fn.TopLevel {
		return false
	}
	if isSkippedName(fn.Name) || slices.Contains(cfg.allowed, fn.Name) {
		return false
	}
	return !isFrameworkName(file.Path, fn.Name)
}

func isSkippedName(name string) bool {
	return slices.Contains([]string{"Error", "String", "TestMain", "main", "init"}, name)
}

func isFrameworkName(file, name string) bool {
	base := path.Base(file)
	isRoute := strings.HasPrefix(base, "+page") ||
		strings.HasPrefix(base, "+layout") ||
		strings.HasPrefix(base, "+server") ||
		strings.HasPrefix(base, "hooks.")
	if !isRoute {
		return false
	}
	if slices.Contains([]string{"load", "actions", "handle"}, name) {
		return true
	}
	return slices.Contains([]string{
		"GET", "POST", "PUT", "PATCH", "DELETE", "HEAD", "OPTIONS",
	}, name)
}

func isCandidateFile(ctx *pass.Context, file string) bool {
	if slices.Contains(strings.Split(file, "/"), "vendor") {
		return false
	}
	src, ok := ctx.Sources.Read(file)
	return ok && !lexer.IsGeneratedSource(src)
}

func functionText(file *syntax.File, fn syntax.Function, src []byte) string {
	if fn.Line < 1 || fn.BodyEnd < fn.Line {
		return ""
	}
	lines := strings.Split(blankComments(src, file.Comments), "\n")
	if fn.Line > len(lines) {
		return ""
	}
	end := min(fn.BodyEnd, len(lines))
	return strings.Join(lines[fn.Line-1:end], "\n")
}

func blankComments(src []byte, comments []syntax.Comment) string {
	buffer := []byte(string(src))
	for _, comment := range comments {
		start := max(comment.Start, 0)
		end := min(comment.End, len(buffer))
		for idx := start; idx < end; idx++ {
			if buffer[idx] != '\n' && buffer[idx] != '\r' {
				buffer[idx] = ' '
			}
		}
	}
	return string(buffer)
}
