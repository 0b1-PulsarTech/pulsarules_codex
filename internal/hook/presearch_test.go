package hook

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/hookcfg"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/projectfile"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/dialect"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/projectfacts"
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge/templates"
)

const renamedClaudeMCP = `{"mcpServers":{"nav":{"command":"gopls","args":["mcp"]},` +
	`"sdk":{"command":"dart","args":["mcp-server"]}}}`

func goProject() map[string]string {
	return map[string]string{
		"go.mod":    "module acme\n\ngo 1.22\n",
		"main.go":   "package main\n",
		".mcp.json": renamedClaudeMCP,
	}
}

func dartProject() map[string]string {
	return map[string]string{
		"pubspec.yaml":  "name: acme\n",
		"lib/main.dart": "void main() {}\n",
		".mcp.json":     renamedClaudeMCP,
	}
}

type steerFixture struct {
	files     map[string]string
	hooks     hookcfg.Entry
	dialect   string
	languages []string
}

func (fx steerFixture) dispatcher(t *testing.T) (*Dispatcher, *bytes.Buffer) {
	t.Helper()
	root := t.TempDir()
	for name, body := range fx.files {
		full := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(full), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	_, assets, err := knowledge.Load("")
	if err != nil {
		t.Fatalf("load knowledge: %v", err)
	}
	in := projectfacts.InputsFor(root, projectfacts.Env{})
	in.Config = &projectfile.File{Hooks: fx.hooks, Languages: fx.languages}
	resolver := projectfacts.New(in)
	disp, out := dispatchCapture(Deps{
		ProjectDir: root, Dialect: fx.dialect, Templates: templates.New(assets),
		Resolver: func() *projectfacts.Resolver { return resolver },
	})
	return disp, out
}

type steerOutput struct {
	HookSpecificOutput struct {
		HookEventName     string `json:"hookEventName"`
		AdditionalContext string `json:"additionalContext"`
		Decision          string `json:"permissionDecision"`
		DecisionReason    string `json:"permissionDecisionReason"`
	} `json:"hookSpecificOutput"`
}

func decodeSteer(t *testing.T, raw string) steerOutput {
	t.Helper()
	var decoded steerOutput
	if strings.TrimSpace(raw) == "" {
		return decoded
	}
	if err := json.Unmarshal([]byte(raw), &decoded); err != nil {
		t.Fatalf("decode hook output: %v (%q)", err, raw)
	}
	return decoded
}

func steerPayload(session, agent, tool, input string) []byte {
	return fmt.Appendf(nil, `{"session_id":%q,"agent_id":%q,"tool_name":%q,"tool_input":%s}`,
		session, agent, tool, input)
}

func bashInput(command string) string {
	encoded, _ := json.Marshal(map[string]string{"command": command})
	return string(encoded)
}

type steerCase struct {
	name     string
	fixture  steerFixture
	tool     string
	input    string
	agent    string
	want     string
	contains []string
	lacks    []string
}

func runSteerCases(t *testing.T, testCases []steerCase) {
	t.Helper()
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			disp, out := testCase.fixture.dispatcher(t)
			payload := steerPayload(
				uniqueSessionID(t),
				testCase.agent,
				testCase.tool,
				testCase.input,
			)
			_ = disp.Dispatch("pre-search", payload)
			assertSteer(t, testCase, out.String())
		})
	}
}

func assertSteer(t *testing.T, testCase steerCase, raw string) {
	t.Helper()
	got := decodeSteer(t, raw).HookSpecificOutput
	text := got.DecisionReason + got.AdditionalContext
	switch testCase.want {
	case "deny":
		if got.Decision != "deny" || got.DecisionReason == "" {
			t.Fatalf("want a deny with a reason, got %q", raw)
		}
	case "context":
		if got.Decision != "" || got.AdditionalContext == "" {
			t.Fatalf("want context only, got %q", raw)
		}
	default:
		if strings.TrimSpace(raw) != "" {
			t.Fatalf("want silence, got %q", raw)
		}
	}
	for _, want := range testCase.contains {
		if !strings.Contains(text, want) {
			t.Errorf("output lacks %q:\n%s", want, text)
		}
	}
	for _, unwanted := range testCase.lacks {
		if strings.Contains(text, unwanted) {
			t.Errorf("output holds %q:\n%s", unwanted, text)
		}
	}
}

func TestPreSearch_Steers(t *testing.T) {
	t.Parallel()

	claude := steerFixture{files: goProject()}
	codex := steerFixture{
		files: map[string]string{
			"go.mod":  "module acme\n",
			"main.go": "package main\n",
			".codex/config.toml": "[mcp_servers.nav]\ncommand = \"gopls\"\nargs = [\"mcp\"]\n" +
				"[mcp_servers.sdk]\ncommand = \"dart\"\nargs = [\"mcp-server\"]\n",
		},
		dialect: dialect.Codex,
	}
	testCases := []steerCase{
		{
			name: "claude denies a Go grep with the renamed server", fixture: claude, tool: "Grep",
			input: `{"pattern":"NewServer","type":"go"}`, want: "deny",
			contains: []string{
				"mcp__nav__go_search", "mcp__nav__go_symbol_references", "ToolSearch",
				"select:mcp__nav__go_search,mcp__nav__go_symbol_references", "pkg.Name",
				`mcp__nav__go_search {"query":"pkg.NewServer"}`,
				"Run this search 2 more times to run it as plain text search",
				"fine for strings and comments, not for symbols",
				"a reminder follows after 3 calls or 5 minutes",
			},
			lacks: []string{"mcp__gopls__"},
		},
		{
			name: "codex denies the same search without ToolSearch", fixture: codex, tool: "Bash",
			input: bashInput("rg 'func NewServer' -t go"), want: "deny",
			contains: []string{"mcp__nav__go_search", "mcp__nav__go_symbol_references"},
			lacks:    []string{"ToolSearch", "select:"},
		},
		{
			name: "a quoted bash pattern with a glob denies", fixture: claude, tool: "Bash",
			input: bashInput(`grep -rn "NewServer" --include=*.go .`), want: "deny",
			contains: []string{"mcp__nav__go_search"},
		},
		{
			name: "a go.work workspace counts as Go", tool: "Grep", want: "deny",
			input: `{"pattern":"NewServer","type":"go"}`,
			fixture: steerFixture{files: map[string]string{
				"go.work": "go 1.22\n", ".mcp.json": renamedClaudeMCP,
			}},
		},
		{
			name: "a go source with no module counts as Go", tool: "Grep", want: "deny",
			input: `{"pattern":"NewServer","type":"go"}`,
			fixture: steerFixture{files: map[string]string{
				"main.go": "package main\n", ".mcp.json": renamedClaudeMCP,
			}},
		},
		{
			name: "a nested module counts as Go", tool: "Grep", want: "deny",
			input: `{"pattern":"NewServer","type":"go"}`,
			fixture: steerFixture{files: map[string]string{
				"svc/go.mod":  "module acme\n",
				"svc/main.go": "package main\n",
				".mcp.json":   renamedClaudeMCP,
			}},
		},
	}
	runSteerCases(t, testCases)
}

func TestPreSearch_SteersAgentsAndModes(t *testing.T) {
	t.Parallel()

	claude := steerFixture{files: goProject()}
	testCases := []steerCase{
		{
			name: "a subagent is denied too", fixture: claude, tool: "Grep", agent: "agent-7",
			input: `{"pattern":"NewServer","glob":"*.go"}`, want: "deny",
		},
		{
			name:    "dart is a nudge by default",
			fixture: steerFixture{files: dartProject()},
			tool:    "Grep",
			input:   `{"pattern":"NewWidget","glob":"**/*.dart"}`,
			want:    "context",
			contains: []string{
				"mcp__sdk__lsp", "resolveWorkspaceSymbol", "mcp__sdk__analyze_files",
				"select:mcp__sdk__lsp,mcp__sdk__analyze_files",
				`mcp__sdk__lsp {"command":"resolveWorkspaceSymbol","query":"NewWidget"}`,
			},
			lacks: []string{"Run this search again", "references"},
		},
		{
			name:    "a bare search inside a Go module only nudges",
			fixture: claude,
			tool:    "Bash",
			input: bashInput(
				"rg NewServer",
			),
			want:     "context",
			contains: []string{"mcp__nav__go_search"},
		},
		{
			name: "find only nudges", fixture: claude, tool: "Bash",
			input: bashInput("find . -name '*.go'"), want: "context",
		},
		{
			name: "the config can turn deny into a nudge",
			fixture: steerFixture{
				files: goProject(),
				hooks: hookcfg.Entry{PreSearch: hookcfg.PreSearch{
					Languages: map[language.ID]hookcfg.LanguageChoice{
						language.Go: {Mode: hookcfg.ModeNudge},
					},
				}},
			},
			tool:  "Grep",
			input: `{"pattern":"NewServer","type":"go"}`,
			want:  "context",
		},
	}
	runSteerCases(t, testCases)
}
