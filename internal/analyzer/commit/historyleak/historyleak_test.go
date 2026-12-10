package historyleak

import (
	"cmp"
	"errors"
	"strconv"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/projectfile"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs"
	wssource "github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/source"
)

type sourceStub struct {
	messages  []vcs.Message
	blobs     []vcs.AddedBlob
	contents  map[string]string
	msgErr    error
	blobErr   error
	streamErr error
	skipped   vcs.Skipped
	note      string
	gotRange  *string
	gotMax    *int
	gotOIDs   *[]string
}

func (src sourceStub) RangeMessages(rng string) ([]vcs.Message, error) {
	if src.gotRange != nil {
		*src.gotRange = rng
	}
	return src.messages, src.msgErr
}

func (src sourceStub) AddedBlobs(string) ([]vcs.AddedBlob, error) {
	return src.blobs, src.blobErr
}

func (src sourceStub) RangeNote(string) string { return src.note }

func (src sourceStub) StreamBlobs(
	oids []string, maxBytes int, visit func(string, []byte),
) (vcs.Skipped, error) {
	if src.gotMax != nil {
		*src.gotMax = maxBytes
	}
	if src.gotOIDs != nil {
		*src.gotOIDs = oids
	}
	for _, oid := range oids {
		if content, found := src.contents[oid]; found {
			visit(oid, []byte(content))
		}
	}
	return src.skipped, src.streamErr
}

var (
	_ source = sourceStub{}

	errGit = errors.New("git unavailable")
)

func configured(private []string) *pass.Context {
	return configuredWith(private, nil, nil)
}

func configuredWith(private any, tool, exempt []string) *pass.Context {
	return &pass.Context{Config: &pass.AnalysisConfig{Analyzers: map[string]pass.AnalyzerConfig{
		ID: {Enabled: true, Params: pass.ParamSet{ParamPrivateTerms: private}},
		"tool-reference": {
			Enabled: true, Params: pass.ParamSet{"terms": tool, "exempt": exempt},
		},
	}}}
}

func messages(texts ...string) []vcs.Message {
	out := make([]vcs.Message, len(texts))
	for idx, text := range texts {
		out[idx] = vcs.Message{Hash: "abcdef1234", Text: text}
	}
	return out
}

type analyzeCase struct {
	name    string
	src     sourceStub
	private []string
	tool    []string
	history string
	want    []string
	// wantInfo lists the info findings expected after the error ones.
	wantInfo []string
	exempt   []string
	skips    []string
	raw      any
}

func analyzeCases() []analyzeCase {
	oneBlob := []vcs.AddedBlob{{Commit: "abcdef1234", Path: "notes.txt", OID: "o1"}}
	return []analyzeCase{
		{name: "no terms is idle", src: sourceStub{messages: messages("acme")}},
		{
			name: "private term in a message", private: []string{"acme"},
			src:  sourceStub{messages: messages(":memo: docs: Mention acme")},
			want: []string{"commit abcdef1 message names a private term"},
		},
		{
			name: "tool term in a message", tool: []string{"zorbtool"},
			src:  sourceStub{messages: messages("written with Zorbtool")},
			want: []string{`commit abcdef1 message names a reference to "zorbtool"`},
		},
		{
			name: "private term in a blob line", private: []string{"acme"},
			src: sourceStub{
				blobs: oneBlob, contents: map[string]string{"o1": "ok\nship to acme now\n"},
			},
			want: []string{"notes.txt:2 commit abcdef1 adds a private term"},
		},
		{
			name: "tool term in a blob", tool: []string{"frobtool"},
			src:  sourceStub{blobs: oneBlob, contents: map[string]string{"o1": "use frobtool\n"}},
			want: []string{`notes.txt:1 commit abcdef1 adds a reference to "frobtool"`},
		},
		{
			name: "clean history", private: []string{"acme"}, tool: []string{"zorbtool"},
			src: sourceStub{
				messages: messages("fix thing"), blobs: oneBlob,
				contents: map[string]string{"o1": "plain text\n"},
			},
		},
		{
			name: "whole words only", private: []string{"acme"},
			src: sourceStub{
				messages: messages("acmeless"), blobs: oneBlob,
				contents: map[string]string{"o1": "acme_core\n"},
			},
		},
		{
			name:    "explicit range failure reports",
			private: []string{"acme"},
			history: "bad..range",
			src:     sourceStub{msgErr: errGit},
			want:    []string{`cannot read the history range "bad..range"`},
		},
		{
			name: "default range failure is silent", private: []string{"acme"},
			src: sourceStub{msgErr: errGit},
		},
		{
			name: "blob list failure reports", private: []string{"acme"}, history: "a..b",
			src:  sourceStub{blobErr: errGit},
			want: []string{"cannot read the blobs of"},
		},
		{
			name: "stream failure reports", private: []string{"acme"}, history: "a..b",
			src:  sourceStub{blobs: oneBlob, streamErr: errGit},
			want: []string{"cannot stream the blobs of"},
		},
	}
}

func scopeCases() []analyzeCase {
	return []analyzeCase{
		{
			name: "exempt glob spares the tool term only", private: []string{"acme"},
			tool: []string{"frobtool"}, exempt: []string{"docs/**"},
			src: sourceStub{
				blobs:    []vcs.AddedBlob{{Commit: "abcdef1234", Path: "docs/a.md", OID: "o1"}},
				contents: map[string]string{"o1": "use frobtool\nship acme\n"},
			},
			want: []string{"docs/a.md:2 commit abcdef1 adds a private term"},
		},
		{
			name: "config file and skipped dirs spare the tool term", tool: []string{"frobtool"},
			skips: []string{"vendor"},
			src: sourceStub{
				blobs: []vcs.AddedBlob{
					{Commit: "abcdef1234", Path: projectfile.Name, OID: "o1"},
					{Commit: "abcdef1234", Path: "vendor/x.txt", OID: "o2"},
				},
				contents: map[string]string{"o1": "terms: [frobtool]\n", "o2": "frobtool\n"},
			},
		},
		{
			name: "private term in a path is redacted", private: []string{"acme"},
			src: sourceStub{
				blobs: []vcs.AddedBlob{
					{Commit: "abcdef1234", Path: "clients/acme/n.txt", OID: "o1abcdef"},
				},
				contents: map[string]string{"o1abcdef": "plain\nship acme\n"},
			},
			want: []string{
				"commit abcdef1 adds a path naming a private term (blob o1abcde)",
				"commit abcdef1 adds a private term (blob o1abcde, line 2)",
			},
		},
		{
			name: "private term in an unreadable blob path", private: []string{"acme"},
			src: sourceStub{
				blobs: []vcs.AddedBlob{{Commit: "abcdef1234", Path: "acme.bin", OID: "o1abcdef"}},
			},
			want: []string{"commit abcdef1 adds a path naming a private term (blob o1abcde)"},
		},
		{
			name: "skipped blobs are listed", private: []string{"acme"},
			src: sourceStub{skipped: vcs.Skipped{
				Binary: []string{"b1abcdef012", "b2abcdef012"}, Truncated: []string{"t1abcdef012"},
			}},
			wantInfo: []string{
				"2 blobs skipped as binary or UTF-16: b1abcde, b2abcde",
				"1 blob read only up to the size cap: t1abcde",
			},
		},
		{
			name: "range note is reported", private: []string{"acme"},
			src:      sourceStub{note: "no upstream: read HEAD --not --remotes"},
			wantInfo: []string{"no upstream: read HEAD --not --remotes"},
		},
	}
}

func configCases() []analyzeCase {
	return []analyzeCase{
		{
			name: "a scalar private param is a config error", raw: "acme",
			src:  sourceStub{messages: messages("acme")},
			want: []string{"private_terms must be a list of non-blank strings"},
		},
		{
			name: "a blank item is a config error", raw: []any{"acme", "  "},
			src:  sourceStub{messages: messages("acme")},
			want: []string{"private_terms must be a list of non-blank strings"},
		},
		{
			name: "an empty item is a config error", raw: []string{""},
			src:  sourceStub{messages: messages("acme")},
			want: []string{"private_terms must be a list of non-blank strings"},
		},
		{
			name: "a non-string item is a config error", raw: []any{"acme", 42},
			src:  sourceStub{messages: messages("acme")},
			want: []string{"private_terms must be a list of non-blank strings"},
		},
	}
}

func pathCases() []analyzeCase {
	twin := func(first, second string) sourceStub {
		return sourceStub{
			blobs: []vcs.AddedBlob{
				{Commit: "abcdef1234", Path: first, OID: "o1abcdef"},
				{Commit: "fedcba9876", Path: second, OID: "o1abcdef"},
			},
			contents: map[string]string{"o1abcdef": "ship acme\n"},
		}
	}
	pathHit := "commit fedcba9 adds a path naming a private term (blob o1abcde)"
	return []analyzeCase{
		{
			name: "empty twins in a term-named dir", private: []string{"acme"},
			src: sourceStub{
				blobs: []vcs.AddedBlob{
					{Commit: "abcdef1234", Path: "a/.gitkeep", OID: "o1abcdef"},
					{Commit: "abcdef1234", Path: "clients/acme/.gitkeep", OID: "o1abcdef"},
				},
				contents: map[string]string{"o1abcdef": ""},
			},
			want: []string{"commit abcdef1 adds a path naming a private term (blob o1abcde)"},
		},
		{
			name: "moved into a term-named dir", private: []string{"acme"},
			src:  twin("p.txt", "clients/acme/p.txt"),
			want: []string{pathHit, "commit abcdef1 adds a private term (blob o1abcde, line 1)"},
		},
		{
			name: "term-named path first redacts the lines", private: []string{"acme"},
			src: twin("acme/p.txt", "p.txt"),
			want: []string{
				"commit abcdef1 adds a path naming a private term (blob o1abcde)",
				"commit abcdef1 adds a private term (blob o1abcde, line 1)",
			},
		},
		{
			name: "second gitlink to the same commit", private: []string{"acme"},
			src: sourceStub{blobs: []vcs.AddedBlob{
				{Commit: "abcdef1234", Path: "vendor/lib", OID: "o1abcdef"},
				{Commit: "fedcba9876", Path: "vendor/acme", OID: "o1abcdef"},
			}},
			want: []string{pathHit},
		},
	}
}

func identityCases() []analyzeCase {
	named := func(msg vcs.Message) sourceStub {
		msg.Hash = "abcdef1234"
		return sourceStub{messages: []vcs.Message{msg}}
	}
	return []analyzeCase{
		{
			name: "author email", private: []string{"acme"},
			src:  named(vcs.Message{Author: vcs.Signature{Email: "me@acme.example"}}),
			want: []string{"commit abcdef1 author email names a private term"},
		},
		{
			name: "committer email", private: []string{"acme"},
			src:  named(vcs.Message{Committer: vcs.Signature{Email: "ops@acme.example"}}),
			want: []string{"commit abcdef1 committer email names a private term"},
		},
		{
			name: "author name", private: []string{"acme"},
			src:  named(vcs.Message{Author: vcs.Signature{Name: "Ann Acme"}}),
			want: []string{"commit abcdef1 author name names a private term"},
		},
		{
			name: "committer name", private: []string{"acme"},
			src:  named(vcs.Message{Committer: vcs.Signature{Name: "Acme Bot"}}),
			want: []string{"commit abcdef1 committer name names a private term"},
		},
		{
			name: "clean identity", private: []string{"acme"},
			src: named(vcs.Message{
				Author:    vcs.Signature{Name: "Ann", Email: "a@example.test"},
				Committer: vcs.Signature{Name: "Cy", Email: "c@example.test"},
			}),
		},
	}
}

func TestAnalyze(t *testing.T) {
	t.Parallel()

	testCases := append(analyzeCases(), scopeCases()...)
	testCases = append(testCases, configCases()...)
	testCases = append(testCases, pathCases()...)
	testCases = append(testCases, identityCases()...)
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			ctx := configuredWith(
				cmp.Or[any](testCase.raw, testCase.private),
				testCase.tool,
				testCase.exempt,
			)
			ctx.Skips = wssource.NewSkipSet(testCase.skips)
			got := NewAnalyzer(testCase.src, testCase.history).Analyze(ctx)
			var texts, infos []string
			for _, each := range got {
				text := each.File + ":" + strconv.Itoa(each.Line) + " " + each.Message
				if each.Severity == finding.SeverityInfo {
					if strings.HasPrefix(each.Message, "scanned ") {
						continue
					}
					infos = append(infos, each.Message)
					continue
				}
				if each.Severity != finding.SeverityError {
					t.Fatalf("severity = %v, want error or info", each.Severity)
				}
				texts = append(texts, text)
			}
			requireContains(t, "finding", texts, testCase.want)
			requireContains(t, "info", infos, testCase.wantInfo)
		})
	}
}

func requireContains(t *testing.T, kind string, got, want []string) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("%ss = %q, want %q", kind, got, want)
	}
	for idx, each := range want {
		if !strings.Contains(strings.TrimPrefix(got[idx], ":0 "), each) {
			t.Fatalf("%s %d = %q, want containing %q", kind, idx, got[idx], each)
		}
	}
}

func TestAnalyze_NilSourceIsIdle(t *testing.T) {
	t.Parallel()

	if got := NewAnalyzer(nil, "").Analyze(configured([]string{"acme"})); got != nil {
		t.Fatalf("findings = %v, want none", got)
	}
}

func TestAnalyze_BoundsAndNeverEchoesPrivateTerm(t *testing.T) {
	t.Parallel()

	var maxBytes int
	var gotRange string
	src := sourceStub{
		blobs:    []vcs.AddedBlob{{Commit: "abcdef1234", Path: "n.txt", OID: "o1"}},
		contents: map[string]string{"o1": strings.Repeat("acme\n", 40)},
		gotMax:   &maxBytes, gotRange: &gotRange,
	}
	got := NewAnalyzer(src, "main..HEAD").Analyze(configured([]string{"acme"}))
	if maxBytes != maxBlobBytes || gotRange != "main..HEAD" {
		t.Fatalf("cap %d range %q", maxBytes, gotRange)
	}
	if len(got) != maxHitsPerBlob+1 {
		t.Fatalf("hits = %d, want the cap %d", len(got), maxHitsPerBlob)
	}
	for _, each := range got {
		if strings.Contains(each.Message, "acme") {
			t.Fatalf("message echoes the private term: %q", each.Message)
		}
	}
}

func TestAnalyze_NoOutputEverHoldsThePrivateTerm(t *testing.T) {
	t.Parallel()

	const term = "zorblax"
	src := sourceStub{
		messages: append(messages("ship zorblax"), vcs.Message{
			Hash:      "abcdef1234",
			Author:    vcs.Signature{Name: "Zorblax Ann", Email: "a@zorblax.example"},
			Committer: vcs.Signature{Name: "Zorblax Cy", Email: "c@zorblax.example"},
		}),
		blobs: []vcs.AddedBlob{
			{Commit: "abcdef1234", Path: "clients/zorblax/hit.txt", OID: "o1abcdef"},
			{Commit: "abcdef1234", Path: "clients/zorblax/blank.txt", OID: "o2abcdef"},
			{Commit: "abcdef1234", Path: "zorblax.bin", OID: "o3abcdef"},
		},
		contents: map[string]string{"o1abcdef": "a zorblax b\n", "o2abcdef": "plain\n"},
		skipped:  vcs.Skipped{Binary: []string{"o3abcdef"}},
	}
	got := NewAnalyzer(src, "main..HEAD").Analyze(configured([]string{term}))
	if len(got) < 10 {
		t.Fatalf("findings = %d, want the message, path, line and skip findings", len(got))
	}
	for _, each := range got {
		all := strings.Join([]string{each.File, each.Message, each.Suggestion}, "|")
		if strings.Contains(strings.ToLower(all), term) {
			t.Fatalf("finding echoes the private term: %q", all)
		}
	}
}

func TestAnalyze_StreamsEachBlobOnce(t *testing.T) {
	t.Parallel()

	var oids []string
	src := sourceStub{
		blobs: []vcs.AddedBlob{
			{Commit: "abcdef1234", Path: "a.txt", OID: "o1"},
			{Commit: "abcdef1234", Path: "b.txt", OID: "o1"},
			{Commit: "abcdef1234", Path: "c.txt", OID: "o2"},
		},
		gotOIDs: &oids,
	}
	NewAnalyzer(src, "a..b").Analyze(configured([]string{"acme"}))
	if len(oids) != 2 || oids[0] != "o1" || oids[1] != "o2" {
		t.Fatalf("streamed ids = %q, want each blob once in order", oids)
	}
}
