package syntax

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/failures"
)

func functionNames(functions []Function) []string {
	names := make([]string, 0, len(functions))
	for _, function := range functions {
		names = append(names, function.Name)
	}
	return names
}

func TestFile_Trimmed(t *testing.T) {
	t.Parallel()

	functions := []Function{
		{Name: "early", Line: 1, BodyStart: 1, BodyEnd: 5},
		{Name: "broken", Line: 10, BodyStart: 10, BodyEnd: 20},
		{Name: "late", Line: 30, BodyStart: 30, BodyEnd: 35},
		{Name: "oneliner", Line: 40},
	}
	testCases := []struct {
		name        string
		partial     []Span
		want        []string
		wantSkipped int
	}{
		{name: "no partial keeps all", want: []string{"early", "broken", "late", "oneliner"}},
		{
			name: "span inside a body", partial: []Span{{Line: 12, EndLine: 13}},
			want: []string{"early", "late", "oneliner"}, wantSkipped: 1,
		},
		{
			name: "span touching the last line", partial: []Span{{Line: 20, EndLine: 25}},
			want: []string{"early", "late", "oneliner"}, wantSkipped: 1,
		},
		{
			name: "span between functions", partial: []Span{{Line: 22, EndLine: 28}},
			want: []string{"early", "broken", "late", "oneliner"},
		},
		{
			name: "span on a line-only function", partial: []Span{{Line: 40, EndLine: 40}},
			want: []string{"early", "broken", "late"}, wantSkipped: 1,
		},
		{
			name: "two spans", partial: []Span{{Line: 3, EndLine: 3}, {Line: 31, EndLine: 32}},
			want: []string{"broken", "oneliner"}, wantSkipped: 2,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			file := &File{Functions: functions, Partial: testCase.partial}
			got, skipped := file.Trimmed()
			if !slices.Equal(functionNames(got.Functions), testCase.want) {
				t.Fatalf("Trimmed() functions = %v, want %v",
					functionNames(got.Functions), testCase.want)
			}
			if skipped != testCase.wantSkipped {
				t.Fatalf("Trimmed() skipped = %d, want %d", skipped, testCase.wantSkipped)
			}
			if len(file.Functions) != len(functions) {
				t.Fatalf("Trimmed() changed the source file: %d functions", len(file.Functions))
			}
		})
	}
}

func TestFile_Trimmed_Closures(t *testing.T) {
	t.Parallel()

	closures := []Function{
		{Name: "early", Kind: FuncClosure, Line: 2, BodyStart: 2, BodyEnd: 3},
		{Name: "broken", Kind: FuncClosure, Line: 12, BodyStart: 12, BodyEnd: 14},
	}
	file := &File{Closures: closures, Partial: []Span{{Line: 13, EndLine: 13}}}
	got, _ := file.Trimmed()
	if !slices.Equal(functionNames(got.Closures), []string{"early"}) {
		t.Fatalf("Trimmed() closures = %v", functionNames(got.Closures))
	}
	if len(file.Closures) != len(closures) {
		t.Fatalf("Trimmed() changed the source file: %d closures", len(file.Closures))
	}
}

func TestFile_Trimmed_SharesWhenNothingSkipped(t *testing.T) {
	t.Parallel()

	file := &File{Functions: []Function{{Name: "a", Line: 1, BodyEnd: 2}}}
	if got, _ := file.Trimmed(); got != file {
		t.Fatal("Trimmed() copied a file with no partial span")
	}
}

type factCase struct {
	name  string
	add   func(file *File, line int)
	lines func(file *File) []int
}

func factKind[Item any](
	name string,
	field func(file *File) *[]Item,
	build func(line int) Item,
	line func(item Item) int,
) factCase {
	return factCase{
		name: name,
		add: func(file *File, at int) {
			slot := field(file)
			*slot = append(*slot, build(at))
		},
		lines: func(file *File) []int { return collect(*field(file), line) },
	}
}

func factCases() []factCase {
	return []factCase{
		factKind("twins", func(file *File) *[]Twin { return &file.Twins },
			func(at int) Twin { return Twin{Line: at, ElseLine: at} },
			func(item Twin) int { return item.Line }),
		factKind("blocks", func(file *File) *[]Block { return &file.Blocks },
			func(at int) Block { return Block{Line: at} },
			func(item Block) int { return item.Line }),
		factKind("elses with their exits", func(file *File) *[]Else { return &file.Elses },
			func(at int) Else { return Else{Line: at, Exit: Exit{Kind: ExitReturn}} },
			func(item Else) int { return item.Line }),
		factKind("numbers", func(file *File) *[]Number { return &file.Numbers },
			func(at int) Number { return Number{Line: at} },
			func(item Number) int { return item.Line }),
		factKind("names", func(file *File) *[]Name { return &file.Names },
			func(at int) Name { return Name{Line: at} },
			func(item Name) int { return item.Line }),
		factKind("contracts", func(file *File) *[]Signature { return &file.Contracts },
			func(at int) Signature { return Signature{Line: at, EndLine: at} },
			func(item Signature) int { return item.Line }),
		factKind("doc sites", func(file *File) *[]DocSite { return &file.DocSites },
			func(at int) DocSite { return DocSite{Line: at} },
			func(item DocSite) int { return item.Line }),
		factKind("throws", func(file *File) *[]Throw { return &file.Throws },
			func(at int) Throw { return Throw{Line: at} },
			func(item Throw) int { return item.Line }),
		factKind("catches", func(file *File) *[]Catch { return &file.Catches },
			func(at int) Catch { return Catch{Line: at} },
			func(item Catch) int { return item.Line }),
		factKind("matchers", func(file *File) *[]Matcher { return &file.Matchers },
			func(at int) Matcher { return Matcher{Line: at} },
			func(item Matcher) int { return item.Line }),
		factKind("null results", func(file *File) *[]NullResult { return &file.NullResults },
			func(at int) NullResult { return NullResult{Line: at} },
			func(item NullResult) int { return item.Line }),
		factKind("imports", func(file *File) *[]Import { return &file.Imports },
			func(at int) Import { return Import{Line: at} },
			func(item Import) int { return item.Line }),
		factKind("exports", func(file *File) *[]Import { return &file.Exports },
			func(at int) Import { return Import{Line: at} },
			func(item Import) int { return item.Line }),
		factKind("type flows", func(file *File) *[]TypeFlow { return &file.TypeFlows },
			func(at int) TypeFlow { return TypeFlow{Line: at} },
			func(item TypeFlow) int { return item.Line }),
		factKind(
			"unordered loops",
			func(file *File) *[]UnorderedLoop { return &file.UnorderedLoops },
			func(at int) UnorderedLoop { return UnorderedLoop{Line: at, EndLine: at} },
			func(item UnorderedLoop) int { return item.Line },
		),
		factKind("type escapes", func(file *File) *[]TypeEscape { return &file.TypeEscapes },
			func(at int) TypeEscape { return TypeEscape{Line: at} },
			func(item TypeEscape) int { return item.Line }),
		factKind("lifetimes", func(file *File) *[]Lifetime { return &file.Lifetimes },
			func(at int) Lifetime { return Lifetime{Line: at} },
			func(item Lifetime) int { return item.Line }),
		factKind("shapes", func(file *File) *[]Shape { return &file.Shapes },
			func(at int) Shape { return Shape{Line: at, EndLine: at} },
			func(item Shape) int { return item.Line }),
		factKind("functions nested in a withheld one",
			func(file *File) *[]Function { return &file.Functions },
			func(at int) Function { return Function{Line: at, BodyEnd: at} },
			func(item Function) int { return item.Line }),
		factKind("error texts", func(file *File) *[]ErrorText { return &file.ErrorTexts },
			func(at int) ErrorText { return ErrorText{Line: at} },
			func(item ErrorText) int { return item.Line }),
		factKind("markup", func(file *File) *[]MarkupNode { return &file.Markup },
			func(at int) MarkupNode { return MarkupNode{Line: at} },
			func(item MarkupNode) int { return item.Line }),
		factKind("self pairs", func(file *File) *[]SelfPair { return &file.SelfPairs },
			func(at int) SelfPair { return SelfPair{Line: at} },
			func(item SelfPair) int { return item.Line }),
		factKind("holds", func(file *File) *[]Hold { return &file.Holds },
			func(at int) Hold { return Hold{Line: at} },
			func(item Hold) int { return item.Line }),
		factKind("early uses",
			func(file *File) *[]failures.EarlyUse { return &file.EarlyUses },
			func(at int) failures.EarlyUse { return failures.EarlyUse{Line: at} },
			func(item failures.EarlyUse) int { return item.Line }),
		factKind(
			"dead statements",
			func(file *File) *[]DeadStatement { return &file.DeadStatements },
			func(at int) DeadStatement { return DeadStatement{Line: at} },
			func(item DeadStatement) int { return item.Line },
		),
	}
}

func TestFile_Trimmed_DropsEveryFactInBrokenSpans(t *testing.T) {
	t.Parallel()

	const insidePartial, insideWithheld, outside = 12, 18, 50
	for _, testCase := range factCases() {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			file := &File{
				Functions: []Function{{Name: "broken", Line: 10, BodyStart: 10, BodyEnd: 20}},
				Partial:   []Span{{Line: 12, EndLine: 13}},
			}
			for _, line := range []int{insidePartial, insideWithheld, outside} {
				testCase.add(file, line)
			}
			got, _ := file.Trimmed()
			if lines := testCase.lines(got); !slices.Equal(lines, []int{outside}) {
				t.Fatalf("Trimmed() kept lines %v, want [%d]", lines, outside)
			}
			if lines := testCase.lines(file); len(lines) < 3 {
				t.Fatalf("Trimmed() changed the source file: lines %v", lines)
			}
		})
	}
}

func collect[Item any](items []Item, line func(item Item) int) []int {
	lines := make([]int, 0, len(items))
	for _, item := range items {
		lines = append(lines, line(item))
	}
	return lines
}

func TestFile_Trimmed_KeepsCommentsInBrokenSpans(t *testing.T) {
	t.Parallel()

	file := &File{
		Functions: []Function{{Name: "broken", Line: 10, BodyStart: 10, BodyEnd: 20}},
		Partial:   []Span{{Line: 12, EndLine: 13}},
		Comments: []Comment{
			{Line: 12, EndLine: 15}, {Line: 18, EndLine: 18}, {Line: 50, EndLine: 50},
		},
	}
	got, _ := file.Trimmed()
	if !slices.Equal(got.Comments, file.Comments) {
		t.Fatalf("Trimmed() comments = %+v, want all of %+v", got.Comments, file.Comments)
	}
}
