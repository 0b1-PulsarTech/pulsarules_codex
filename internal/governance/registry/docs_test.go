package registry

import (
	"cmp"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const coreBlock = "core"

type docBlock struct {
	label      string
	start, end int
}

func coreGroups() []string {
	return []string{
		"Content analyzers", "Syntax analyzers", "Style analyzers", "Architecture analyzers",
	}
}

func docsPath() string {
	return filepath.Join("..", "..", "..", "docs", "reference", "analyzers.md")
}

func blockListings(label string) []Listing {
	var kept []Listing
	for _, listing := range Catalog() {
		inCore := label == coreBlock && slices.Contains(coreGroups(), listing.Group)
		if !listing.Internal && (listing.Group == label || inCore) {
			kept = append(kept, listing)
		}
	}
	return kept
}

func cell(text string) string {
	return strings.ReplaceAll(text, "|", `\|`)
}

func renderBlock(listings []Listing) string {
	var out strings.Builder
	out.WriteString("| ID | Scope | Rule | Severity |\n| --- | --- | --- | --- |\n")
	for _, listing := range listings {
		rule := "-"
		if listing.Rule != "" {
			rule = "`" + listing.Rule + "`"
		}
		fmt.Fprintf(&out, "| `%s` | %s | %s | %s |\n",
			listing.ID, listing.Scope, rule, cell(listing.Severity))
	}
	out.WriteString("\n| ID | Param | Default | Notes |\n| --- | --- | --- | --- |\n")
	for _, listing := range listings {
		for _, param := range listing.Params {
			notes := param.Doc
			if param.PerPath {
				notes += " (per path)"
			}
			fmt.Fprintf(&out, "| `%s` | `%s` | %s | %s |\n",
				listing.ID, param.Name, cell(cmp.Or(param.Default, "-")), cell(notes))
		}
	}
	return out.String()
}

func findBlocks(doc string) []docBlock {
	const (
		docsBeginPrefix = "<!-- BEGIN GENERATED: "
		docsBeginSuffix = " -->\n"
		docsEndMarker   = "<!-- END GENERATED -->"
	)
	var blocks []docBlock
	for offset := 0; offset < len(doc); {
		begin := strings.Index(doc[offset:], docsBeginPrefix)
		if begin < 0 {
			break
		}
		begin += offset
		labelEnd := strings.Index(doc[begin:], docsBeginSuffix)
		finish := strings.Index(doc[begin:], docsEndMarker)
		if labelEnd < 0 || finish < 0 {
			break
		}
		blocks = append(blocks, docBlock{
			label: doc[begin+len(docsBeginPrefix) : begin+labelEnd],
			start: begin + labelEnd + len(docsBeginSuffix),
			end:   begin + finish,
		})
		offset = begin + finish + len(docsEndMarker)
	}
	return blocks
}

func regenerate(doc string, blocks []docBlock) string {
	for _, block := range slices.Backward(blocks) {
		doc = doc[:block.start] + renderBlock(blockListings(block.label)) + doc[block.end:]
	}
	return doc
}

func TestAnalyzerDocs_Generated(t *testing.T) {
	t.Parallel()

	raw, err := os.ReadFile(docsPath())
	if err != nil {
		t.Fatalf("read docs/reference/analyzers.md: %v", err)
	}
	doc := string(raw)
	want := regenerate(doc, findBlocks(doc))
	if os.Getenv("UPDATE_GOLDEN") != "" {
		if err = os.WriteFile(docsPath(), []byte(want), 0o644); err != nil {
			t.Fatalf("write docs/reference/analyzers.md: %v", err)
		}
		return
	}
	if doc != want {
		t.Errorf(
			"generated tables in docs/reference/analyzers.md are stale; run task gen:docs and review",
		)
	}
}

func TestAnalyzerDocs_CoverEveryGroup(t *testing.T) {
	t.Parallel()

	raw, err := os.ReadFile(docsPath())
	if err != nil {
		t.Fatalf("read docs/reference/analyzers.md: %v", err)
	}
	labels := map[string]bool{}
	for _, block := range findBlocks(string(raw)) {
		labels[block.label] = true
	}
	for _, listing := range Catalog() {
		inCore := labels[coreBlock] && slices.Contains(coreGroups(), listing.Group)
		if !listing.Internal && !labels[listing.Group] && !inCore {
			t.Errorf("%s: group %q has no generated block", listing.ID, listing.Group)
		}
	}
}

func TestAnalyzerDocs_ExplainLimits(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name, path, want string
	}{
		{
			name: "the unclosed-resource paragraph",
			path: docsPath(),
			want: "- `unclosed-resource`: a file opened into a local",
		},
		{
			name: "the unchecked-value paragraph",
			path: docsPath(),
			want: "- `unchecked-value`: a value used before the error",
		},
		{
			name: "the hold fact row",
			path: filepath.Join(filepath.Dir(docsPath()), "ir-type-facts.md"),
			want: "| `File.Holds` | `CapHolds` |",
		},
		{
			name: "the early use fact row",
			path: filepath.Join(filepath.Dir(docsPath()), "ir-type-facts.md"),
			want: "| `File.EarlyUses` | `CapEarlyUses` |",
		},
		{
			name: "the mixed-receivers paragraph",
			path: docsPath(),
			want: "- `mixed-receivers`: a Go type whose methods",
		},
		{
			name: "the pointer receiver fact",
			path: filepath.Join(filepath.Dir(docsPath()), "ir-type-facts.md"),
			want: "`Function.PointerReceiver`",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			raw, err := os.ReadFile(testCase.path)
			if err != nil {
				t.Fatalf("read %s: %v", testCase.path, err)
			}
			if !strings.Contains(string(raw), testCase.want) {
				t.Errorf("%s lacks %q", testCase.path, testCase.want)
			}
		})
	}
}
