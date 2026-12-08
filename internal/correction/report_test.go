package correction

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func sampleResult() Result {
	return Result{
		Scanned: 10, Found: 4,
		Clusters: []Cluster{{
			Count:      3,
			Sessions:   []string{"s1abcdefgh", "s2"},
			Dates:      []string{"2026-11-01", "2026-11-02"},
			Excerpts:   []string{"never add comments"},
			Suggestion: Suggestion{KindAnalyzer, "doc-comment"},
		}},
	}
}

func TestWriteText(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name        string
		noExcerpts  bool
		wantInclude []string
		wantExclude []string
	}{
		{
			name: "with excerpts",
			wantInclude: []string{
				"scanned=10 found=4 clusters=1",
				"count=3",
				"analyzer doc-comment",
				"s1abcdef",
				"never add comments",
				"user text",
			},
			wantExclude: []string{"s1abcdefgh"},
		},
		{
			name:       "without excerpts",
			noExcerpts: true,
			wantInclude: []string{
				"scanned=10 found=4 clusters=1",
				"count=3",
				"analyzer doc-comment",
			},
			wantExclude: []string{"never add comments", "user text"},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			var out bytes.Buffer
			if err := WriteText(&out, sampleResult(), testCase.noExcerpts); err != nil {
				t.Fatalf("WriteText: %v", err)
			}
			for _, want := range testCase.wantInclude {
				if !strings.Contains(out.String(), want) {
					t.Errorf("output lacks %q:\n%s", want, out.String())
				}
			}
			for _, unwanted := range testCase.wantExclude {
				if strings.Contains(out.String(), unwanted) {
					t.Errorf("output has %q:\n%s", unwanted, out.String())
				}
			}
		})
	}
}

func TestWriteJSON(t *testing.T) {
	t.Parallel()

	var out bytes.Buffer
	if err := WriteJSON(&out, sampleResult(), true); err != nil {
		t.Fatalf("WriteJSON: %v", err)
	}
	var decoded struct {
		Scanned  int `json:"scanned"`
		Found    int `json:"found"`
		Clusters []struct {
			Count      int      `json:"count"`
			Excerpts   []string `json:"excerpts"`
			Suggestion struct {
				Kind string `json:"kind"`
				ID   string `json:"id"`
			} `json:"suggestion"`
		} `json:"clusters"`
	}
	if err := json.Unmarshal(out.Bytes(), &decoded); err != nil {
		t.Fatalf("output is not JSON: %v\n%s", err, out.String())
	}
	if decoded.Scanned != 10 || decoded.Found != 4 || len(decoded.Clusters) != 1 {
		t.Fatalf("decoded = %+v", decoded)
	}
	cluster := decoded.Clusters[0]
	if cluster.Count != 3 || cluster.Suggestion.ID != "doc-comment" || len(cluster.Excerpts) != 0 {
		t.Fatalf("cluster = %+v, want count 3, the analyzer id and no excerpts", cluster)
	}
}
