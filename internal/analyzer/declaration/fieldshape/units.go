package fieldshape

import (
	"cmp"
	"path"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/declaration/fieldshape/mirror"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/identwords"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language/lexer"
)

type entry struct {
	name   string
	typ    string
	ident  string
	kind   syntax.TypeKind
	words  []string
	isBool bool
}

type unit struct {
	mirror.Place
	pkg     string
	kind    syntax.ShapeKind
	entries []entry
	tagged  bool
}

type group struct {
	prefix  string
	members []entry
}

func (member entry) suffix() string {
	return strings.ToLower(strings.Join(member.words[1:], ""))
}

func (member entry) flat() string {
	return strings.ToLower(strings.Join(member.words, ""))
}

func prefixGroups(entries []entry, ignored []string) []group {
	var groups []group
	index := map[string]int{}
	for _, member := range entries {
		if len(member.words) < 2 {
			continue
		}
		prefix := strings.ToLower(member.words[0])
		if slices.Contains(ignored, prefix) {
			continue
		}
		at, seen := index[prefix]
		if !seen {
			at = len(groups)
			index[prefix] = at
			groups = append(groups, group{prefix: prefix})
		}
		groups[at].members = append(groups[at].members, member)
	}
	return groups
}

func (items group) isBound() bool { return items.prefix == "max" || items.prefix == "min" }

func (items group) allFunc() bool {
	return !slices.ContainsFunc(items.members, func(member entry) bool {
		return member.kind != syntax.KindFunc
	})
}

func (items group) allBool() bool {
	return !slices.ContainsFunc(items.members, func(member entry) bool { return !member.isBool })
}

func collect(ctx *pass.Context, cfg settings) []unit {
	modules := newModuleIndex(ctx)
	skipped := flaggedPaths(ctx)
	var units []unit
	judged := Describe().Languages
	for file := range ctx.RepoUnits(syntax.CapShapes) {
		if !slices.Contains(judged, file.Language) {
			continue
		}
		if skipped[file.Path] || cfg.testSupport.Match(file.Path) ||
			!isCandidateFile(ctx, file.Path) {
			continue
		}
		for _, shape := range file.Shapes {
			if shape.Wire && !cfg.wireTypes {
				continue
			}
			place := mirror.Place{
				Module: modules.of(file.Path, file.Language), Path: file.Path,
				Name: shape.Name, Line: shape.Line, Language: file.Language,
			}
			units = append(units, unit{
				Place: place, pkg: file.PackagePath, kind: shape.Kind,
				entries: entriesOf(shape), tagged: mostlyTagged(shape),
			})
		}
	}
	return units
}

func entriesOf(shape syntax.Shape) []entry {
	entries := make([]entry, 0, len(shape.Fields))
	for _, field := range shape.Fields {
		if field.Embedded {
			continue
		}
		entries = append(entries, entry{
			name: field.Name, typ: field.Type, ident: identityOf(field), kind: field.Kind,
			words: identwords.Split(field.Name), isBool: field.Bool,
		})
	}
	return entries
}

func identityOf(field syntax.ShapeField) string {
	var ident strings.Builder
	ident.WriteString(field.Type)
	for _, ref := range field.Refs {
		ident.WriteString("\x00" + ref.Package + "\x01" + ref.Name)
	}
	return ident.String()
}

func mostlyTagged(shape syntax.Shape) bool {
	const shareNumerator, shareDenominator = 2, 3
	named, tagged := 0, 0
	for _, field := range shape.Fields {
		if field.Embedded {
			continue
		}
		named++
		if len(field.Tags) > 0 {
			tagged++
		}
	}
	return named > 0 && tagged*shareDenominator >= named*shareNumerator
}

func flaggedPaths(ctx *pass.Context) map[string]bool {
	flagged := map[string]bool{}
	for _, change := range ctx.ChangedFiles {
		if change.IsTest || change.Generated || change.GeneratedHeader {
			flagged[change.Path] = true
		}
	}
	return flagged
}

func isCandidateFile(ctx *pass.Context, file string) bool {
	segments := strings.Split(file, "/")
	for _, skipped := range []string{"vendor", "testdata", "fixtures", "fixture"} {
		if slices.Contains(segments, skipped) {
			return false
		}
	}
	if ctx.TestClassifier.IsTest(file) {
		return false
	}
	if ctx.Sources == nil {
		return true
	}
	src, ok := ctx.Sources.Read(path.Clean(file))
	return ok && !lexer.IsGeneratedSource(src)
}

func compareUnits(first, second *unit) int {
	return cmp.Or(strings.Compare(first.Path, second.Path), cmp.Compare(first.Line, second.Line))
}
