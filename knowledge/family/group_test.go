package family

import (
	"strings"
	"testing"
)

const groupedBase = `## Clauses: alpha

### one

One text.

### two

Two text.

## Clauses: beta

### three

Three text.
`

const (
	alphaClauses = "### one\n\n### two\n"
	betaClauses  = "### three\n"
	allClauses   = "### one\n\n### two\n\n### three\n"
)

type groupSpec struct {
	lang    string
	id      string
	group   string
	clauses string
}

func groupedParts(t *testing.T, baseBody string) Base {
	t.Helper()

	base, err := ParseBase("base.md", Source{
		Meta:      []byte("family: demo\nlanguages: [go, typescript]\n"),
		Body:      baseBody,
		FirstLine: 1,
	})
	if err != nil {
		t.Fatalf("ParseBase: %v", err)
	}
	return base
}

func groupedFiles(t *testing.T, specs []groupSpec) []LangFile {
	t.Helper()

	files := make([]LangFile, 0, len(specs))
	for _, spec := range specs {
		meta := "id: " + spec.id + "\ntarget: rules/" + spec.id + ".md\n"
		if spec.group != "" {
			meta += "group: " + spec.group + "\n"
		}
		doc, err := ParseLang(spec.lang+"/"+spec.id+".md", Source{
			Meta: []byte(meta),
			Body: "# T\n\n> Summary.\n\n## When\n\n- Always.\n\n## Clauses\n\n" +
				spec.clauses,
			FirstLine: 1,
		})
		if err != nil {
			t.Fatalf("ParseLang %s: %v", spec.id, err)
		}
		files = append(files, LangFile{Lang: spec.lang, Doc: doc})
	}
	return files
}

func TestBuild_Groups(t *testing.T) {
	t.Parallel()

	fam, err := Build(groupedParts(t, groupedBase), groupedFiles(t, []groupSpec{
		{"go", "go-alpha", "alpha", alphaClauses},
		{"go", "go-beta", "beta", betaClauses},
		{"typescript", "ts-all", "", allClauses},
	}))
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	wants := map[string]string{
		"go-alpha": "1. One text.\n2. Two text.\n",
		"go-beta":  "1. Three text.\n",
		"ts-all":   "1. One text.\n2. Two text.\n3. Three text.\n",
	}
	for _, member := range fam.Members {
		if !strings.Contains(member.Rendered.Body, wants[member.ID]) {
			t.Errorf("%s body = %q, want %q", member.ID, member.Rendered.Body, wants[member.ID])
		}
	}
}

func TestBuild_GroupErrors(t *testing.T) {
	t.Parallel()

	tsAll := groupSpec{"typescript", "ts-all", "", allClauses}
	testCases := []struct {
		name  string
		specs []groupSpec
		want  string
	}{
		{
			"missing group",
			[]groupSpec{{"go", "go-alpha", "alpha", alphaClauses}, tsAll},
			`group "beta"`,
		},
		{
			"duplicate group",
			[]groupSpec{
				{"go", "go-alpha", "alpha", alphaClauses},
				{"go", "go-again", "alpha", alphaClauses},
				{"go", "go-beta", "beta", betaClauses},
				tsAll,
			},
			`group "alpha"`,
		},
		{
			"ungrouped file beside a group",
			[]groupSpec{
				{"go", "go-all", "", allClauses},
				{"go", "go-beta", "beta", betaClauses},
				tsAll,
			},
			`group "beta"`,
		},
		{
			"unknown group",
			[]groupSpec{{"go", "go-nope", "nope", betaClauses}},
			`group "nope"`,
		},
		{
			"group with the wrong concepts",
			[]groupSpec{{"go", "go-alpha", "alpha", allClauses}},
			`unknown concept "three"`,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			files := groupedFiles(t, testCase.specs)
			_, err := Build(groupedParts(t, groupedBase), files)
			if err == nil || !strings.Contains(err.Error(), testCase.want) {
				t.Fatalf("Build error = %v, want it to contain %q", err, testCase.want)
			}
		})
	}
}

func TestParseBase_GroupErrors(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		body string
		want string
	}{
		{
			"duplicate concept across groups",
			"## Clauses: alpha\n\n### one\n\nText.\n\n## Clauses: beta\n\n### one\n\nText.\n",
			`duplicate concept "one"`,
		},
		{
			"duplicate group name",
			"## Clauses: alpha\n\n### one\n\nText.\n\n## Clauses: alpha\n\n### two\n\nText.\n",
			`duplicate group "alpha"`,
		},
		{
			"plain beside grouped",
			"## Clauses\n\n### one\n\nText.\n\n## Clauses: beta\n\n### two\n\nText.\n",
			"plain and grouped",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			_, err := ParseBase("base.md", Source{
				Meta:      []byte("family: demo\nlanguages: [go]\n"),
				Body:      testCase.body,
				FirstLine: 1,
			})
			if err == nil || !strings.Contains(err.Error(), testCase.want) {
				t.Fatalf("ParseBase error = %v, want it to contain %q", err, testCase.want)
			}
		})
	}
}
