package trackerref

import "testing"

func TestFinder_Find(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		text string
		want string
	}{
		{"project key", "see ACME-42.", "ACME-42"},
		{"project key with digits", "see AB2-42", "AB2-42"},
		{"key in parentheses", "TODO(ACME-42): drop it", "ACME-42"},
		{"two keys joined", "ACME-42/ACME-43", "ACME-42"},
		{
			"key in a url",
			"https://tracker.test/browse/ACME-42",
			"https://tracker.test/browse/ACME-42",
		},
		{
			"pull request url", "see https://git.test/acme/app/pull/45#discussion",
			"https://git.test/acme/app/pull/45#discussion",
		},
		{
			"issue url",
			"(https://git.test/acme/app/issues/45)",
			"https://git.test/acme/app/issues/45",
		},
		{
			"merge request url", "https://git.test/acme/app/-/merge_requests/45",
			"https://git.test/acme/app/-/merge_requests/45",
		},
		{"hash number", "hack, fixes #123", "#123"},
		{"short hash number after a verb", "closes #7", "#7"},
		{"repository and number", "same as acme/app#45", "acme/app#45"},
		{"pull request noun", "added in PR 45 for speed", "PR 45"},
		{"pull request words", "from pull request 45", "request 45"},
		{"merge request noun", "from MR !45", "MR !45"},
		{"pull request hash", "PR #4", "#4"},
		{"issue number that ends the clause", "tracked in issue 45.", "issue 45"},

		{"standards", "UTF-8, SHA-256, ISO-8601 and RFC-7231", ""},
		{"vulnerability id", "blocks CVE-2021-42574", ""},
		{"licence", "SPDX: MIT-0 or GPL-3", ""},
		{"cipher suite", "uses AES-128-GCM", ""},
		{"decision record", "decided in ADR-12", ""},
		{"lowercase words", "a x-1 and prul-106 value", ""},
		{"one letter", "the X-1 grid", ""},
		{"snake constant", "MAX_SIZE-1 is the last index", ""},
		{"arithmetic", "reads N-1 items", ""},
		{"code span", "the `ACME-42` sample and `#123`", ""},
		{"ordinal hash", "the #1 cause", ""},
		{"clause number", "per clause #12 of the rule", ""},
		{"step number", "step #10 runs last", ""},
		{"colour of six digits", "paints #123456", ""},
		{"colour of three digits", "text color #333", ""},
		{"issue as a verb", "we issue 45 requests", ""},
		{"card digits", "a card 16 digits long", ""},
		{"plain url", "https://docs.test/guide/45", ""},
		{"standard url", "https://docs.test/rfc/RFC-7231", ""},
		{"date", "since 2026-12-26", ""},
		{"plain prose", "the pull request is open", ""},
		{"title", "ask Mr 45", ""},
	}
	find := newFinder(defaultStandards())
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got, _ := find.find(testCase.text); got != testCase.want {
				t.Fatalf("find(%q) = %q, want %q", testCase.text, got, testCase.want)
			}
		})
	}
}
