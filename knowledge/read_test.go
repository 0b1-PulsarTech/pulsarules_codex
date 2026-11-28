package knowledge

import (
	"errors"
	"maps"
	"strings"
	"testing"
	"testing/fstest"

	"gopkg.in/yaml.v3"
)

func TestReadSkillSidecars_NonRouter(t *testing.T) {
	t.Parallel()

	idx, _, err := Load("")
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	for _, skill := range idx.Skills {
		body := idx.Body(KindSkill, skill.ID)
		if skill.ID == "project-router" {
			if body != "" {
				t.Errorf("project-router must not carry a sidecar, got %d bytes", len(body))
			}
			continue
		}
		if body == "" {
			t.Errorf("skill %q has no sidecar body", skill.ID)
			continue
		}
		if strings.Contains(body, "## Mandatory workflow") {
			t.Errorf("skill %q sidecar still hand-duplicates ## Mandatory workflow", skill.ID)
		}
		if strings.Contains(body, "## Validation checklist") {
			t.Errorf("skill %q sidecar still hand-duplicates ## Validation checklist", skill.ID)
		}
		if strings.Contains(body, "## Forbidden actions") && skill.ID != "git-history" {
			t.Errorf("skill %q sidecar still hand-duplicates ## Forbidden actions", skill.ID)
		}
	}
}

func TestReadRouter_Loaded(t *testing.T) {
	t.Parallel()

	idx, _, err := Load("")
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	router := idx.Router
	if len(router.Baseline.Always) == 0 {
		t.Error("router baseline.always is empty")
	}
	if len(router.Dispatch) == 0 {
		t.Error("router dispatch is empty")
	}
	if len(router.Order) == 0 {
		t.Error("router order is empty")
	}
	if router.Baseline.Always[0].Skill != "go-style" {
		t.Errorf("first baseline skill = %q, want go-style", router.Baseline.Always[0].Skill)
	}
}

func TestReadRouter_MissingYAML(t *testing.T) {
	t.Parallel()

	standards := fstest.MapFS{
		"skills.yaml": {
			Data: []byte("skills:\n  - id: real\n    name: Real\n    order: 1\n"),
		},
		"rules/README.md":     {Data: []byte("# rules\n")},
		"patterns/README.md":  {Data: []byte("# patterns\n")},
		"workflows/README.md": {Data: []byte("# workflows\n")},
		"skills/real.md": {
			Data: []byte("---\nid: real\nname: Real\n---\n## Mandatory workflow\n"),
		},
	}

	idx, err := readIndex(standards, kindsRequired)
	if err != nil {
		t.Fatalf("readIndex: %v", err)
	}
	if len(idx.Router.Dispatch) != 0 {
		t.Errorf("expected empty router, got %d dispatch rows", len(idx.Router.Dispatch))
	}
}

func TestReadRouter_MalformedYAMLReturnsError(t *testing.T) {
	t.Parallel()

	standards := fstest.MapFS{
		"skills.yaml": {
			Data: []byte("skills:\n  - id: real\n    name: Real\n    order: 1\n"),
		},
		"rules/README.md":     {Data: []byte("# rules\n")},
		"patterns/README.md":  {Data: []byte("# patterns\n")},
		"workflows/README.md": {Data: []byte("# workflows\n")},
		"skills/real.md": {
			Data: []byte("---\nid: real\nname: Real\n---\n## Mandatory workflow\n"),
		},
		"router.yaml": {Data: []byte("router: [not, a, mapping]\n")},
	}

	if _, err := readIndex(standards, kindsRequired); err == nil {
		t.Fatal("expected error for malformed router.yaml, got nil")
	} else {
		if _, ok := errors.AsType[*yaml.TypeError](err); !ok {
			t.Fatalf("error = %v, want a YAML parse error wrapping yaml.TypeError", err)
		}
	}
}

func TestReadSkillSidecars_UnknownID(t *testing.T) {
	t.Parallel()

	standards := fstest.MapFS{
		"skills.yaml": {
			Data: []byte("skills:\n  - id: real\n    name: Real\n    order: 1\n"),
		},
		"rules/README.md":     {Data: []byte("# rules\n")},
		"patterns/README.md":  {Data: []byte("# patterns\n")},
		"workflows/README.md": {Data: []byte("# workflows\n")},
		"skills/real.md": {
			Data: []byte("---\nid: real\nname: Real\n---\n## Mandatory workflow\n"),
		},
		"skills/ghost.md": {
			Data: []byte("---\nid: ghost\nname: Ghost\n---\n## Mandatory workflow\n"),
		},
	}

	if _, err := readIndex(standards, kindsRequired); err == nil {
		t.Fatal("expected error for sidecar with unknown skill id, got nil")
	} else if !errors.Is(err, errUnknownSkill) {
		t.Fatalf("error = %v, want error wrapping errUnknownSkill", err)
	}
}

func TestReadSkillSidecars_DuplicateIDRejected(t *testing.T) {
	t.Parallel()

	standards := fstest.MapFS{
		"skills.yaml": {
			Data: []byte("skills:\n  - id: real\n    name: Real\n    order: 1\n"),
		},
		"rules/README.md":     {Data: []byte("# rules\n")},
		"patterns/README.md":  {Data: []byte("# patterns\n")},
		"workflows/README.md": {Data: []byte("# workflows\n")},
		"skills/real.md": {
			Data: []byte("---\nid: real\nname: Real\n---\n## Mandatory workflow\n"),
		},
		"skills/real2.md": {
			Data: []byte("---\nid: real\nname: Real\n---\n## Mandatory workflow\n"),
		},
	}

	if _, err := readIndex(standards, kindsRequired); err == nil {
		t.Fatal("expected error for duplicate sidecar id, got nil")
	} else if !errors.Is(err, errDuplicateSkill) {
		t.Fatalf("error = %v, want error wrapping errDuplicateSkill", err)
	}
}

func TestReadIndex_DuplicateIDRejected(t *testing.T) {
	t.Parallel()

	rule := "---\nid: dup\nname: Dup\n---\nbody\n"
	baseFS := func(extra fstest.MapFS) fstest.MapFS {
		standards := fstest.MapFS{
			"skills.yaml":         {Data: []byte("skills:\n  - id: real\n    name: Real\n")},
			"rules/README.md":     {Data: []byte("# rules\n")},
			"patterns/README.md":  {Data: []byte("# patterns\n")},
			"workflows/README.md": {Data: []byte("# workflows\n")},
		}
		maps.Copy(standards, extra)
		return standards
	}
	testCases := []struct {
		name      string
		standards fstest.MapFS
		want      string
	}{
		{
			"rule files", baseFS(fstest.MapFS{
				"rules/one.md": {Data: []byte(rule)},
				"rules/two.md": {Data: []byte(rule)},
			}),
			`load rules: duplicate rules id "dup"`,
		},
		{
			"skills.yaml", baseFS(fstest.MapFS{
				"skills.yaml": {Data: []byte(
					"skills:\n  - id: real\n    name: A\n  - id: real\n    name: B\n")},
			}),
			`duplicate skill id "real"`,
		},
		{
			"references.yaml", baseFS(fstest.MapFS{
				"references.yaml": {Data: []byte(
					"references:\n  - id: ref\n    title: A\n  - id: ref\n    title: B\n")},
			}),
			`load references: duplicate reference id "ref"`,
		},
		{
			"profiles.yaml", baseFS(fstest.MapFS{
				"profiles.yaml": {Data: []byte("profiles:\n  - id: go\n  - id: go\n")},
			}),
			`load profiles: duplicate profile id "go"`,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			_, err := readIndex(testCase.standards, kindsRequired)
			if err == nil || err.Error() != testCase.want {
				t.Errorf("readIndex error = %v, want %q", err, testCase.want)
			}
		})
	}
}

func TestReadIndex_YAMLPanicShapeIsAnError(t *testing.T) {
	t.Parallel()

	const crafted = "<<: ~\n{!!str []: x} : x\n"
	baseFS := func(extra fstest.MapFS) fstest.MapFS {
		standards := fstest.MapFS{
			"skills.yaml":         {Data: []byte("skills:\n  - id: real\n    name: Real\n")},
			"rules/README.md":     {Data: []byte("# rules\n")},
			"patterns/README.md":  {Data: []byte("# patterns\n")},
			"workflows/README.md": {Data: []byte("# workflows\n")},
		}
		maps.Copy(standards, extra)
		return standards
	}
	testCases := []struct {
		name      string
		standards fstest.MapFS
		want      string
	}{
		{
			"front matter", baseFS(fstest.MapFS{
				"rules/one.md": {Data: []byte("---\n" + crafted + "---\nbody\n")},
			}),
			`load rules: parse "rules/one.md": yaml: runtime error: hash of unhashable type`,
		},
		{
			"skills.yaml", baseFS(fstest.MapFS{
				"skills.yaml": {Data: []byte(crafted)},
			}),
			`parse skills.yaml: yaml: runtime error: hash of unhashable type`,
		},
		{
			"router.yaml", baseFS(fstest.MapFS{
				"router.yaml": {Data: []byte(crafted)},
			}),
			`load router: parse router.yaml: yaml: runtime error: hash of unhashable type`,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			_, err := readIndex(testCase.standards, kindsRequired)
			if err == nil || !strings.HasPrefix(err.Error(), testCase.want) {
				t.Errorf("readIndex error = %v, want prefix %q", err, testCase.want)
			}
		})
	}
}

func TestIndexMerge(t *testing.T) {
	t.Parallel()

	base, _, err := Load("")
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	skillsBefore := len(base.Skills)
	if err = base.Merge(overlayIndex(t, validOverlayFiles())); err != nil {
		t.Fatalf("Merge: %v", err)
	}
	if !base.SkillExists("acme-ops") || !base.WorkflowExists("acme-flow") {
		t.Error("overlay items missing after Merge")
	}
	if !strings.Contains(base.Body(KindSkill, "acme-ops"), "ACME_TRACKER_URL") {
		t.Error("overlay skill body missing after Merge")
	}
	if len(base.Skills) != skillsBefore+1 {
		t.Errorf("skills = %d, want %d", len(base.Skills), skillsBefore+1)
	}
}

func TestIndexMerge_Clash(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		mutate  func(files map[string]string)
		wantErr string
	}{
		{"duplicate skill id", func(files map[string]string) {
			files["standards/skills.yaml"] = "skills:\n  - id: go-style\n    name: Mine\n" +
				"    description: Shadow.\n"
			delete(files, "standards/skills/acme-ops.md")
		}, `duplicate skill id "go-style"`},
		{"duplicate rule id", func(files map[string]string) {
			files["standards/rules/naming.md"] = "---\nid: naming\nname: Mine\n" +
				"description: Shadow.\n---\n\nbody\n"
		}, `duplicate rule id "naming"`},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			files := validOverlayFiles()
			testCase.mutate(files)
			base, _, err := Load("")
			if err != nil {
				t.Fatalf("Load: %v", err)
			}
			skillsBefore := len(base.Skills)

			err = base.Merge(overlayIndex(t, files))
			if err == nil || !strings.Contains(err.Error(), testCase.wantErr) {
				t.Fatalf("err = %v, want it to contain %q", err, testCase.wantErr)
			}
			if len(base.Skills) != skillsBefore {
				t.Errorf("failed merge changed the index: %d skills", len(base.Skills))
			}
		})
	}
}

func TestIndexMerge_Dispatch(t *testing.T) {
	t.Parallel()

	files := validOverlayFiles()
	files["standards/router.yaml"] = "router:\n  dispatch:\n    - signal: Acme ops\n      skills:\n        - acme-ops\n"
	overlay := overlayIndex(t, files)
	base, _, err := Load("")
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	rows := len(base.Router.Dispatch)
	if err = base.Merge(overlay); err != nil {
		t.Fatalf("Merge: %v", err)
	}
	if len(base.Router.Dispatch) != rows+1 {
		t.Errorf("dispatch rows = %d, want %d", len(base.Router.Dispatch), rows+1)
	}
}

func TestReadIndex_BodyOffset(t *testing.T) {
	t.Parallel()

	standards := fstest.MapFS{
		"skills.yaml": {
			Data: []byte("skills:\n  - id: real\n    name: Real\n    order: 1\n"),
		},
		"rules/one.md": {
			Data: []byte("---\nid: one\nname: One\ndescription: d\n---\n\nbody\n"),
		},
		"patterns/README.md":  {Data: []byte("# patterns\n")},
		"workflows/README.md": {Data: []byte("# workflows\n")},
		"skills/real.md": {
			Data: []byte("---\nid: real\nname: Real\n---\n## Mandatory workflow\n"),
		},
	}

	idx, err := readIndex(standards, kindsRequired)
	if err != nil {
		t.Fatalf("readIndex: %v", err)
	}
	if got := idx.BodyOffset(KindRule, "one"); got != 5 {
		t.Errorf("BodyOffset = %d, want 5 lines of frontmatter", got)
	}
	if got := idx.BodyOffset(KindRule, "missing"); got != 0 {
		t.Errorf("BodyOffset of an unknown id = %d, want 0", got)
	}
}
