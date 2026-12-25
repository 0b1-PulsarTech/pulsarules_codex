package list

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge/clause"
)

func loadIndex(tb testing.TB) *knowledge.Index {
	tb.Helper()

	idx, _, err := knowledge.Load("")
	if err != nil {
		tb.Fatalf("Load: %v", err)
	}
	return idx
}

func TestWriteList_UnenforcedText(t *testing.T) {
	t.Parallel()

	var out strings.Builder
	req := request{idx: loadIndex(t), kind: "rules", unenforced: true}
	if err := writeList(&out, req); err != nil {
		t.Fatalf("writeList: %v", err)
	}
	lines := strings.Split(strings.TrimSuffix(out.String(), "\n"), "\n")
	last := lines[len(lines)-1]
	rows := lines[:len(lines)-1]
	judged := clause.Gaps(req.idx).Judgment
	if want := fmt.Sprintf("%d unenforced, %d judgment", len(rows), judged); last != want {
		t.Errorf("count line = %q, want %q", last, want)
	}
	if len(rows) == 0 {
		t.Fatal("expected some unenforced clauses")
	}
	ruleOf := func(row string) string { return strings.SplitN(row, "#", 2)[0] }
	if !slices.IsSortedFunc(rows, func(left, right string) int {
		return strings.Compare(ruleOf(left), ruleOf(right))
	}) {
		t.Errorf("rows are not sorted by rule: %q", rows[:5])
	}
	if !strings.Contains(rows[0], "#") {
		t.Errorf("row %q lacks rule#anchor", rows[0])
	}
}

func TestWriteList_UnenforcedJSON(t *testing.T) {
	t.Parallel()

	var out strings.Builder
	req := request{idx: loadIndex(t), kind: "rules", unenforced: true, format: formatJSON}
	if err := writeList(&out, req); err != nil {
		t.Fatalf("writeList: %v", err)
	}
	var payload struct {
		Count   int `json:"count"`
		Clauses []struct {
			Rule   string `json:"rule"`
			Anchor string `json:"anchor"`
			Title  string `json:"title"`
		} `json:"clauses"`
	}
	if err := json.Unmarshal([]byte(out.String()), &payload); err != nil {
		t.Fatalf("json: %v\n%s", err, out.String())
	}
	if payload.Count == 0 || payload.Count != len(payload.Clauses) {
		t.Errorf("count = %d, clauses = %d", payload.Count, len(payload.Clauses))
	}
}

func TestWriteList_UnenforcedRejects(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		req  request
	}{
		{name: "another kind", req: request{kind: "patterns", unenforced: true}},
		{name: "json without the flag", req: request{kind: "rules", format: formatJSON}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			testCase.req.idx = &knowledge.Index{}
			if err := writeList(&strings.Builder{}, testCase.req); err == nil {
				t.Error("expected an error")
			}
		})
	}
}
