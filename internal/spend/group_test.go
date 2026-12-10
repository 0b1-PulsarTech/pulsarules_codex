package spend

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func sampleTurns() []Turn {
	return []Turn{
		{
			Session: "s1",
			Agent:   MainAgent,
			Tokens:  Tokens{Input: 10, Output: 10},
			Tools:   []string{"Bash", "Read"},
		},
		{
			Session: "s2",
			Agent:   "fixer",
			Tokens:  Tokens{CacheRead: 100},
			Skills:  []string{"go-style"},
		},
		{Session: "s2", Agent: "fixer", Tokens: Tokens{CacheWrite: 50}},
	}
}

func TestGroup_ByDimension(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		by   Dimension
		want []Row
	}{
		{
			"session",
			BySession,
			[]Row{
				{
					Key:    "s2",
					Count:  2,
					Tokens: Tokens{CacheRead: 100, CacheWrite: 50},
					Total:  150,
					Top:    true,
				},
				{Key: "s1", Count: 1, Tokens: Tokens{Input: 10, Output: 10}, Total: 20},
			},
		},
		{
			"agent",
			ByAgent,
			[]Row{
				{
					Key:    "fixer",
					Count:  2,
					Tokens: Tokens{CacheRead: 100, CacheWrite: 50},
					Total:  150,
					Top:    true,
				},
				{Key: MainAgent, Count: 1, Tokens: Tokens{Input: 10, Output: 10}, Total: 20},
			},
		},
		{
			"skill",
			BySkill,
			[]Row{
				{Key: "go-style", Count: 1, Tokens: Tokens{CacheRead: 100}, Total: 100, Top: true},
				{
					Key:    noSkill,
					Count:  2,
					Tokens: Tokens{Input: 10, Output: 10, CacheWrite: 50},
					Total:  70,
				},
			},
		},
		{
			"tool",
			ByTool,
			[]Row{
				{
					Key:    noTool,
					Count:  2,
					Tokens: Tokens{CacheRead: 100, CacheWrite: 50},
					Total:  150,
					Top:    true,
				},
				{Key: "Bash", Count: 1, Tokens: Tokens{Input: 5, Output: 5}, Total: 10},
				{Key: "Read", Count: 1, Tokens: Tokens{Input: 5, Output: 5}, Total: 10},
			},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := Group(sampleTurns(), testCase.by, 1)
			if len(got.Rows) != len(testCase.want) {
				t.Fatalf("rows = %+v, want %+v", got.Rows, testCase.want)
			}
			for idx, want := range testCase.want {
				if got.Rows[idx] != want {
					t.Errorf("row %d = %+v, want %+v", idx, got.Rows[idx], want)
				}
			}
		})
	}
}

func TestReport_TextMarksTopAndJSONRoundTrips(t *testing.T) {
	t.Parallel()

	result := Group(sampleTurns(), ByAgent, 1)
	var text bytes.Buffer
	if err := WriteText(&text, result); err != nil {
		t.Fatalf("WriteText: %v", err)
	}
	if !strings.Contains(text.String(), "* fixer") || !strings.Contains(text.String(), "88.2%") {
		t.Errorf("text report = %q, want the top fixer row marked at 88.2%%", text.String())
	}
	var raw bytes.Buffer
	if err := WriteJSON(&raw, result); err != nil {
		t.Fatalf("WriteJSON: %v", err)
	}
	var back Result
	if err := json.Unmarshal(raw.Bytes(), &back); err != nil || back.Total != result.Total {
		t.Errorf("json round trip = %+v, %v, want total %+v", back.Total, err, result.Total)
	}
}

func TestGroup_RowsSumToTotal(t *testing.T) {
	t.Parallel()

	turns := []Turn{
		{
			Session: "s1",
			Tokens:  Tokens{Input: 10},
			Tools:   []string{"A", "B", "C"},
			Skills:  []string{"x", "y"},
		},
		{Session: "s1", Tokens: Tokens{Output: 7}},
	}
	for _, by := range []Dimension{BySession, ByAgent, BySkill, ByTool} {
		got := Group(turns, by, 1)
		var sum int64
		for _, row := range got.Rows {
			sum += row.Total
		}
		if sum != got.Total.Total() {
			t.Errorf(
				"%s: rows sum to %d, want total %d (%+v)",
				by,
				sum,
				got.Total.Total(),
				got.Rows,
			)
		}
	}
}

func TestGroup_LabelsUnit(t *testing.T) {
	t.Parallel()

	if got := Group(nil, ByTool, 1).Unit; got != "uses" {
		t.Errorf("tool unit = %q, want uses", got)
	}
	if got := Group(nil, BySession, 1).Unit; got != "turns" {
		t.Errorf("session unit = %q, want turns", got)
	}
}

func TestWriteText_StripsControlCharacters(t *testing.T) {
	t.Parallel()

	result := Group([]Turn{{Session: "bad\x1b[31mkey", Tokens: Tokens{Input: 1}}}, BySession, 1)
	var text bytes.Buffer
	if err := WriteText(&text, result); err != nil {
		t.Fatalf("WriteText: %v", err)
	}
	if strings.Contains(text.String(), "\x1b") || strings.Count(text.String(), "\n") != 3 {
		t.Errorf("report = %q, want no escape and one line per row", text.String())
	}
}

func TestGroup_GrandTotalIsIndependentOfDimension(t *testing.T) {
	t.Parallel()

	for _, by := range []Dimension{BySession, ByAgent, BySkill, ByTool} {
		if got := Group(sampleTurns(), by, 1).Total.Total(); got != 170 {
			t.Errorf("%s: grand total = %d, want 170", by, got)
		}
	}
}
