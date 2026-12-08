package correction

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/transcript"
)

func message(session, date, text string) transcript.Message {
	return transcript.Message{Session: session, Date: date, Text: text}
}

func TestMine(t *testing.T) {
	t.Parallel()

	messages := []transcript.Message{
		message("s2", "2026-11-05", "never add a comment above the function"),
		message("s1", "2026-11-01", "Don't add comments above functions"),
		message("s1", "2026-11-02", "stop adding a comment above the function"),
		message("s3", "2026-11-03", "never push the branch to the remote"),
		message("s3", "2026-11-04", "please add a flag"),
		message("s3", "2026-11-04", "no, wrong"),
	}
	opts := Options{Threshold: 0.4, MinCount: 2, MaxExcerpts: 2}

	got := Mine(messages, opts)

	if got.Scanned != 6 || got.Found != 5 {
		t.Fatalf("Scanned=%d Found=%d, want 6 and 5", got.Scanned, got.Found)
	}
	if len(got.Clusters) != 1 {
		t.Fatalf("clusters = %+v, want exactly one", got.Clusters)
	}
	cluster := got.Clusters[0]
	if cluster.Count != 3 {
		t.Errorf("Count = %d, want 3", cluster.Count)
	}
	if want := []string{"s1", "s2"}; !slices.Equal(cluster.Sessions, want) {
		t.Errorf("Sessions = %v, want %v", cluster.Sessions, want)
	}
	if want := []string{
		"2026-11-01",
		"2026-11-02",
		"2026-11-05",
	}; !slices.Equal(
		cluster.Dates,
		want,
	) {
		t.Errorf("Dates = %v, want %v", cluster.Dates, want)
	}
	if len(cluster.Excerpts) != 2 {
		t.Errorf("Excerpts = %v, want 2", cluster.Excerpts)
	}
	if cluster.Suggestion != (Suggestion{KindNew, ""}) {
		t.Errorf("Suggestion = %+v, want a new clause candidate", cluster.Suggestion)
	}
}

func TestMine_MinCountAndOrder(t *testing.T) {
	t.Parallel()

	messages := []transcript.Message{
		message("s1", "2026-11-01", "never push the branch"),
		message("s1", "2026-11-02", "never push the branch"),
		message("s1", "2026-11-03", "never use sed for edits"),
		message("s1", "2026-11-04", "never use sed for edits"),
		message("s1", "2026-11-05", "never use sed for edits"),
		message("s1", "2026-11-06", "stop touching the lockfile"),
	}
	testCases := []struct {
		name     string
		minCount int
		want     []int
	}{
		{"min count two keeps both repeats, biggest first", 2, []int{3, 2}},
		{"min count three keeps one", 3, []int{3}},
		{"min count one keeps singletons", 1, []int{3, 2, 1}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := Mine(messages, Options{Threshold: 0.5, MinCount: testCase.minCount})
			var sizes []int
			for _, cluster := range got.Clusters {
				sizes = append(sizes, cluster.Count)
			}
			if !slices.Equal(sizes, testCase.want) {
				t.Fatalf("sizes = %v, want %v", sizes, testCase.want)
			}
		})
	}
}

func TestMine_IsDeterministicAcrossInputOrder(t *testing.T) {
	t.Parallel()

	forward := []transcript.Message{
		message("s1", "2026-11-01", "never push the branch"),
		message("s2", "2026-11-02", "never push the branch now"),
		message("s3", "2026-11-03", "stop touching the lockfile"),
		message("s4", "2026-11-04", "stop touching the lockfile again"),
	}
	reversed := slices.Clone(forward)
	slices.Reverse(reversed)
	opts := Options{Threshold: 0.4, MinCount: 2, MaxExcerpts: 2}

	left, right := Mine(forward, opts), Mine(reversed, opts)

	if len(left.Clusters) != 2 || len(right.Clusters) != 2 {
		t.Fatalf("clusters = %d and %d, want 2 and 2", len(left.Clusters), len(right.Clusters))
	}
	for index := range left.Clusters {
		if !slices.Equal(left.Clusters[index].Excerpts, right.Clusters[index].Excerpts) {
			t.Errorf("cluster %d differs by input order", index)
		}
	}
}

func TestMine_SuggestsANamedAnalyzer(t *testing.T) {
	t.Parallel()

	messages := []transcript.Message{
		message("s1", "2026-11-01", "never leave a doc-comment on a function"),
		message("s2", "2026-11-02", "stop adding the doc-comment on a function"),
	}
	opts := Options{
		Threshold: 0.3, MinCount: 2, Known: []Known{{ID: "doc-comment", Kind: KindAnalyzer}},
	}

	got := Mine(messages, opts)

	if len(got.Clusters) != 1 ||
		got.Clusters[0].Suggestion != (Suggestion{KindAnalyzer, "doc-comment"}) {
		t.Fatalf("Mine() = %+v, want one cluster suggesting the analyzer", got.Clusters)
	}
}
