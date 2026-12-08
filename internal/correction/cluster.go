package correction

import (
	"cmp"
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/transcript"
)

const (
	DefaultThreshold = 0.4
	DefaultMinCount  = 2
)

type Options struct {
	Threshold   float64
	MinCount    int
	MaxExcerpts int
	Home        string
	Known       []Known
}

type Cluster struct {
	Count      int
	Sessions   []string
	Dates      []string
	Excerpts   []string
	Suggestion Suggestion
}

type Result struct {
	Scanned  int
	Found    int
	Clusters []Cluster
}

type group struct {
	seed     []string
	messages []transcript.Message
}

func Mine(messages []transcript.Message, opts Options) Result {
	const defaultExcerpts = 2
	opts.Threshold = cmp.Or(opts.Threshold, DefaultThreshold)
	opts.MinCount = cmp.Or(opts.MinCount, DefaultMinCount)
	opts.MaxExcerpts = cmp.Or(opts.MaxExcerpts, defaultExcerpts)
	corrections := make([]transcript.Message, 0, len(messages))
	for _, message := range messages {
		if IsCorrection(message.Text) {
			corrections = append(corrections, message)
		}
	}
	slices.SortFunc(corrections, compareMessages)
	result := Result{Scanned: len(messages), Found: len(corrections)}
	for _, bucket := range groupBy(corrections, opts.Threshold) {
		if len(bucket.messages) >= opts.MinCount {
			result.Clusters = append(result.Clusters, build(bucket.messages, opts))
		}
	}
	slices.SortStableFunc(result.Clusters, func(left, right Cluster) int {
		return cmp.Compare(right.Count, left.Count)
	})
	return result
}

func compareMessages(left, right transcript.Message) int {
	return cmp.Or(
		cmp.Compare(left.Date, right.Date),
		cmp.Compare(left.Session, right.Session),
		cmp.Compare(left.Text, right.Text),
	)
}

func groupBy(messages []transcript.Message, threshold float64) []group {
	skip := stopwords()
	var groups []group
	for _, message := range messages {
		words := contentWords(message.Text, skip)
		if len(words) == 0 {
			continue
		}
		index := slices.IndexFunc(groups, func(candidate group) bool {
			return jaccard(candidate.seed, words) >= threshold
		})
		if index < 0 {
			groups = append(groups, group{seed: words})
			index = len(groups) - 1
		}
		groups[index].messages = append(groups[index].messages, message)
	}
	return groups
}

func jaccard(left, right []string) float64 {
	shared := 0
	for _, word := range left {
		if _, found := slices.BinarySearch(right, word); found {
			shared++
		}
	}
	return float64(shared) / float64(len(left)+len(right)-shared)
}

func build(messages []transcript.Message, opts Options) Cluster {
	cluster := Cluster{Count: len(messages)}
	texts := make([]string, 0, len(messages))
	for _, message := range messages {
		cluster.Sessions = append(cluster.Sessions, message.Session)
		cluster.Dates = append(cluster.Dates, message.Date)
		texts = append(texts, message.Text)
		excerpt := Excerpt(message.Text, opts.Home)
		if len(cluster.Excerpts) < opts.MaxExcerpts && !slices.Contains(cluster.Excerpts, excerpt) {
			cluster.Excerpts = append(cluster.Excerpts, excerpt)
		}
	}
	slices.Sort(cluster.Sessions)
	cluster.Sessions = slices.Compact(cluster.Sessions)
	cluster.Dates = slices.Compact(cluster.Dates)
	cluster.Suggestion = suggest(texts, opts.Known)
	return cluster
}
