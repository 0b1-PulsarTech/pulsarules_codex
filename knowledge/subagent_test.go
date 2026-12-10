package knowledge

import (
	"maps"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
)

func TestSubagentSkills(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		agent Subagent
		want  []string
	}{
		{"none", Subagent{}, nil},
		{"preload only", Subagent{PreloadSkills: []string{"a"}}, []string{"a"}},
		{"load only", Subagent{LoadSkills: []string{"b"}}, []string{"b"}},
		{
			"union deduped in order",
			Subagent{PreloadSkills: []string{"a", "b"}, LoadSkills: []string{"b", "c"}},
			[]string{"a", "b", "c"},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			if got := testCase.agent.Skills(); !slices.Equal(got, testCase.want) {
				t.Errorf("Skills() = %v, want %v", got, testCase.want)
			}
		})
	}
}

func subagentStandards(files fstest.MapFS) fstest.MapFS {
	standards := fstest.MapFS{
		"skills.yaml":         {Data: []byte("skills:\n  - id: real\n    name: Real\n")},
		"rules/README.md":     {Data: []byte("# rules\n")},
		"patterns/README.md":  {Data: []byte("# patterns\n")},
		"workflows/README.md": {Data: []byte("# workflows\n")},
	}
	maps.Copy(standards, files)
	return standards
}

func agentFile(id string, order string) *fstest.MapFile {
	return &fstest.MapFile{Data: []byte(
		"---\nid: " + id + "\nname: N\ntier: fast\naccess: read-only\norder: " + order +
			"\n---\n\n## Return contract\n\nbody\n",
	)}
}

func TestSubagentIndex(t *testing.T) {
	t.Parallel()

	idx, err := readIndex(subagentStandards(fstest.MapFS{
		"subagents/zed.md":   agentFile("zed", "1"),
		"subagents/alpha.md": agentFile("alpha", "2"),
		"subagents/beta.md":  agentFile("beta", "1"),
	}), kindsRequired)
	if err != nil {
		t.Fatalf("readIndex: %v", err)
	}
	order := make([]string, 0, len(idx.Subagents))
	for _, agent := range idx.SubagentsOrdered() {
		order = append(order, agent.ID)
	}
	if want := []string{"beta", "zed", "alpha"}; !slices.Equal(order, want) {
		t.Errorf("SubagentsOrdered = %v, want %v", order, want)
	}
}

func TestSubagentIndex_Lookups(t *testing.T) {
	t.Parallel()

	idx, err := readIndex(subagentStandards(fstest.MapFS{
		"subagents/zed.md":   agentFile("zed", "1"),
		"subagents/alpha.md": agentFile("alpha", "2"),
	}), kindsRequired)
	if err != nil {
		t.Fatalf("readIndex: %v", err)
	}
	if agent, ok := idx.Subagent("alpha"); !ok || agent.Tier != TierFast ||
		agent.Access != AccessReadOnly {
		t.Errorf("Subagent(alpha) = %+v, %v", agent, ok)
	}
	if agent, _ := idx.Subagent("zed"); agent.Path != "subagents/zed.md" {
		t.Errorf("Path = %q, want subagents/zed.md", agent.Path)
	}
	if !idx.SubagentExists("zed") || idx.SubagentExists("ghost") {
		t.Error("SubagentExists wrong")
	}
	if idx.Body(KindSubagent, "zed") == "" {
		t.Error("subagent body missing")
	}
}

func TestReadIndex_SubagentFailures(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name      string
		standards fstest.MapFS
		want      string
	}{
		{
			"duplicate id",
			fstest.MapFS{
				"subagents/one.md": agentFile("dup", "1"),
				"subagents/two.md": agentFile("dup", "2"),
			},
			`load subagents: duplicate subagents id "dup"`,
		},
		{
			"unknown frontmatter key",
			fstest.MapFS{
				"subagents/one.md": {
					Data: []byte("---\nid: one\nname: N\nteir: fast\n---\nbody\n"),
				},
			},
			`load subagents: parse "subagents/one.md"`,
		},
		{
			"empty id",
			fstest.MapFS{
				"subagents/one.md": {Data: []byte("---\nname: N\n---\nbody\n")},
			},
			`has empty id`,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			_, err := readIndex(subagentStandards(testCase.standards), kindsRequired)
			if err == nil || !strings.Contains(err.Error(), testCase.want) {
				t.Fatalf("readIndex error = %v, want %q", err, testCase.want)
			}
			if testCase.name == "unknown frontmatter key" &&
				!strings.Contains(err.Error(), "teir") {
				t.Errorf("error %v does not name the key", err)
			}
		})
	}
}

func TestReadIndex_SubagentDirectoryOptional(t *testing.T) {
	t.Parallel()

	idx, err := readIndex(subagentStandards(nil), kindsRequired)
	if err != nil {
		t.Fatalf("readIndex: %v", err)
	}
	if len(idx.Subagents) != 0 {
		t.Errorf("subagents = %d, want 0", len(idx.Subagents))
	}
}

func TestIndexMerge_Subagents(t *testing.T) {
	t.Parallel()

	files := validOverlayFiles()
	files["standards/subagents/acme-scribe.md"] = string(agentFile("acme-scribe", "5").Data)
	base, _, err := Load("")
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	before := len(base.Subagents)
	if err = base.Merge(overlayIndex(t, files)); err != nil {
		t.Fatalf("Merge: %v", err)
	}
	if !base.SubagentExists("acme-scribe") || len(base.Subagents) != before+1 {
		t.Errorf("subagent missing after Merge: %d", len(base.Subagents))
	}
	if base.Body(KindSubagent, "acme-scribe") == "" {
		t.Error("overlay subagent body missing after Merge")
	}
}

func TestIndexMerge_SubagentClash(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		id      string
		wantErr string
	}{
		{"exact duplicate", "acme-scribe", `duplicate subagent id "acme-scribe"`},
		{"case-insensitive duplicate", "ACME-Scribe", `duplicate subagent id "ACME-Scribe"`},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			files := validOverlayFiles()
			files["standards/subagents/"+testCase.id+".md"] = string(
				agentFile(testCase.id, "5").Data,
			)
			base, _, err := Load("")
			if err != nil {
				t.Fatalf("Load: %v", err)
			}
			base.subagents.Add("acme-scribe", Subagent{ID: "acme-scribe"})
			base.publish()
			before := len(base.Subagents)

			err = base.Merge(overlayIndex(t, files))
			if err == nil || !strings.Contains(err.Error(), testCase.wantErr) {
				t.Fatalf("err = %v, want %q", err, testCase.wantErr)
			}
			if len(base.Subagents) != before {
				t.Errorf("failed merge changed the index")
			}
		})
	}
}

func TestSubagent_AllowsMCP(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		mcp    []string
		server string
		want   bool
	}{
		{"named server", []string{"gopls", "dart"}, "dart", true},
		{"other server", []string{"gopls"}, "dart", false},
		{"no declaration", nil, "dart", false},
		{"wildcard allows any", []string{MCPAll}, "dart", true},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			agent := Subagent{MCP: testCase.mcp}
			if got := agent.AllowsMCP(testCase.server); got != testCase.want {
				t.Errorf("AllowsMCP(%q) = %v, want %v", testCase.server, got, testCase.want)
			}
		})
	}
}
