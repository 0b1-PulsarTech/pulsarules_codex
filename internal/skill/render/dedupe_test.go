package render

import (
	"strings"
	"testing"
)

type repeatCase struct {
	name    string
	sources []source
	want    map[string][]string
}

func one(name, key, body string) source {
	return source{name: name, sections: map[string]string{key: body}}
}

func repeatCases() []repeatCase {
	const long = "Config-driven impl selection happens only in bootstrap."
	const stays = "Fresh entry long enough to be kept here."
	const fenced = "Short line.\n#### " + long + "\n1. " + long + "\n```go\n" + long + "\n```"
	return []repeatCase{
		{
			"same line in two sources keeps the first",
			[]source{
				one("one", "validation", "- [ ] "+long),
				one("two", "validation", "- [ ] "+long+"\n- [ ] "+stays),
			},
			map[string][]string{"Validation checklist": {"- [ ] " + long, "- [ ] " + stays}},
		},
		{
			"marker and spacing are ignored",
			[]source{
				one("one", "forbidden", "- "+long),
				one("two", "forbidden", "-   "+long+"\n- "+stays),
			},
			map[string][]string{"Forbidden": {"- " + long, "- " + stays}},
		},
		{
			"the same line in a later section is dropped",
			[]source{{name: "one", sections: map[string]string{
				"forbidden": "- " + long, "validation": "- [ ] " + long,
			}}},
			map[string][]string{"Forbidden": {"- " + long}},
		},
		{
			"a plain line repeating a numbered one is dropped, the number stays",
			[]source{
				{name: "one", sections: map[string]string{"must": "7. " + long, "recipe": long}},
				one("two", "must", "7. "+long),
			},
			map[string][]string{"Must": {"7. " + long, "7. " + long}},
		},
		{
			"continuation lines leave with their entry",
			[]source{
				one("one", "forbidden", "- "+long+"\n  and its continuation line."),
				one("two", "forbidden", "- "+long+"\n  and its continuation line.\n- "+stays),
			},
			map[string][]string{
				"Forbidden": {"- " + long + "\n  and its continuation line.", "- " + stays},
			},
		},
		{
			"short, heading, numbered and fenced lines repeat freely",
			[]source{one("one", "must", fenced), one("two", "must", fenced)},
			map[string][]string{"Must": {fenced, fenced}},
		},
		{
			"a source left empty is omitted",
			[]source{one("one", "when", "- "+long), one("two", "when", "- "+long)},
			map[string][]string{"When this applies": {"- " + long}},
		},
	}
}

func TestMergeSections_DropsRepeatedLines(t *testing.T) {
	t.Parallel()

	for _, testCase := range repeatCases() {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := map[string][]string{}
			for _, section := range mergeSections(testCase.sources) {
				for _, item := range section.Items {
					got[section.Heading] = append(got[section.Heading], item.Body)
				}
			}
			for heading, want := range testCase.want {
				if strings.Join(got[heading], "|") != strings.Join(want, "|") {
					t.Errorf("%s = %q, want %q", heading, got[heading], want)
				}
			}
			if len(got) != len(testCase.want) {
				t.Errorf("sections = %v, want %v", got, testCase.want)
			}
		})
	}
}

func TestMergeSections_RepeatedBlankLinesCollapse(t *testing.T) {
	t.Parallel()

	const long = "A paragraph line that appears in two sources of a skill."
	merged := mergeSections([]source{
		one("one", "recipe", long),
		one("two", "recipe", "Intro line.\n\n"+long+"\n\nTail line."),
	})
	want := "Intro line.\n\nTail line."
	if got := merged[0].Items[1].Body; got != want {
		t.Errorf("body = %q, want %q", got, want)
	}
}
