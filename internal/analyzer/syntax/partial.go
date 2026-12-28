package syntax

import "slices"

type Span struct{ Line, EndLine int }

func (span Span) Overlaps(other Span) bool {
	return span.Line <= other.EndLine && other.Line <= span.EndLine
}

func (fn Function) Span() Span {
	return Span{Line: fn.Line, EndLine: max(fn.Line, fn.BodyStart, fn.BodyEnd)}
}

func (file *File) Trimmed() (kept *File, skipped int) {
	if len(file.Partial) == 0 {
		return file, 0
	}
	broken := slices.Clone(file.Partial)
	for _, fn := range file.Functions {
		if span := fn.Span(); slices.ContainsFunc(file.Partial, span.Overlaps) {
			broken = append(broken, span)
		}
	}
	trimmed := *file
	for _, drop := range factFilters() {
		drop(&trimmed, broken)
	}
	return &trimmed, len(file.Functions) - len(trimmed.Functions)
}

type factFilter func(file *File, broken []Span)

func factFilters() []factFilter {
	return slices.Concat(sourceFilters(), analysisFilters(), markupFilters())
}

func sourceFilters() []factFilter {
	return []factFilter{
		spanFilter(func(file *File) *[]Function { return &file.Functions }, Function.Span),
		spanFilter(func(file *File) *[]Function { return &file.Closures }, Function.Span),
		lineFilter(
			func(file *File) *[]Block { return &file.Blocks },
			func(item Block) int { return item.Line },
		),
		lineFilter(
			func(file *File) *[]Else { return &file.Elses },
			func(item Else) int { return item.Line },
		),
		lineFilter(
			func(file *File) *[]Number { return &file.Numbers },
			func(item Number) int { return item.Line },
		),
		lineFilter(
			func(file *File) *[]Name { return &file.Names },
			func(item Name) int { return item.Line },
		),
		lineFilter(
			func(file *File) *[]DocSite { return &file.DocSites },
			func(item DocSite) int { return item.Line },
		),
		lineFilter(
			func(file *File) *[]Throw { return &file.Throws },
			func(item Throw) int { return item.Line },
		),
		lineFilter(
			func(file *File) *[]Catch { return &file.Catches },
			func(item Catch) int { return item.Line },
		),
		lineFilter(
			func(file *File) *[]Matcher { return &file.Matchers },
			func(item Matcher) int { return item.Line },
		),
		lineFilter(
			func(file *File) *[]NullResult { return &file.NullResults },
			func(item NullResult) int { return item.Line },
		),
		lineFilter(
			func(file *File) *[]Import { return &file.Imports },
			func(item Import) int { return item.Line },
		),
		lineFilter(
			func(file *File) *[]Import { return &file.Exports },
			func(item Import) int { return item.Line },
		),
		lineFilter(
			func(file *File) *[]Signature { return &file.Signatures },
			func(item Signature) int { return item.Line },
		),
		contractFilter(),
		spanFilter(
			func(file *File) *[]Call { return &file.Calls },
			func(item Call) Span { return Span{Line: item.Line, EndLine: item.EndLine} },
		),
		spanFilter(
			func(file *File) *[]Call { return &file.Constructions },
			func(item Call) Span { return Span{Line: item.Line, EndLine: item.EndLine} },
		),
		lineFilter(
			func(file *File) *[]Ref { return &file.Refs },
			func(item Ref) int { return item.Line },
		),
		lineFilter(
			func(file *File) *[]Escape { return &file.Escapes },
			func(item Escape) int { return item.Line },
		),
		lineFilter(
			func(file *File) *[]Send { return &file.Sends },
			func(item Send) int { return item.Line },
		),
		lineFilter(
			func(file *File) *[]Field { return &file.Fields },
			func(item Field) int { return item.Line },
		),
	}
}

func analysisFilters() []factFilter {
	return []factFilter{
		lineFilter(
			func(file *File) *[]IfTree { return &file.Ifs },
			func(item IfTree) int { return item.Line },
		),
		lineFilter(
			func(file *File) *[]Comparison { return &file.Comparisons },
			func(item Comparison) int { return item.Line },
		),
		lineFilter(
			func(file *File) *[]ErrorText { return &file.ErrorTexts },
			func(item ErrorText) int { return item.Line },
		),
		lineFilter(
			func(file *File) *[]Declaration { return &file.Declarations },
			func(item Declaration) int { return item.Line },
		),
		lineFilter(
			func(file *File) *[]Scope { return &file.Scopes },
			func(item Scope) int { return item.Line },
		),
		lineFilter(
			func(file *File) *[]TypeEscape { return &file.TypeEscapes },
			func(item TypeEscape) int { return item.Line },
		),
		lineFilter(
			func(file *File) *[]Lifetime { return &file.Lifetimes },
			func(item Lifetime) int { return item.Line },
		),
		spanFilter(func(file *File) *[]Shape { return &file.Shapes }, Shape.Span),
		spanFilter(
			func(file *File) *[]UnorderedLoop { return &file.UnorderedLoops },
			func(item UnorderedLoop) Span { return Span{Line: item.Line, EndLine: item.EndLine} },
		),
		lineFilter(
			func(file *File) *[]TypeFlow { return &file.TypeFlows },
			func(item TypeFlow) int { return item.Line },
		),
	}
}

func lineFilter[Item any](field func(file *File) *[]Item, line func(item Item) int) factFilter {
	return spanFilter(
		field,
		func(item Item) Span { return Span{Line: line(item), EndLine: line(item)} },
	)
}

func spanFilter[Item any](field func(file *File) *[]Item, span func(item Item) Span) factFilter {
	return func(file *File, broken []Span) {
		slot := field(file)
		kept := make([]Item, 0, len(*slot))
		for _, item := range *slot {
			if !slices.ContainsFunc(broken, span(item).Overlaps) {
				kept = append(kept, item)
			}
		}
		*slot = kept
	}
}
