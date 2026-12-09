package skillgate

import (
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/hookcfg"
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

func embeddedGate(t *testing.T) Gate {
	t.Helper()
	idx, _, err := knowledge.Load("")
	if err != nil {
		t.Fatalf("load knowledge: %v", err)
	}
	return Gate{
		Index: idx, Installed: func(string) bool { return true },
		Store: Store{Dir: t.TempDir()}, Agents: Agents{ProjectDir: "/repo", Home: t.TempDir()},
	}
}

func editCall(file string) Call {
	return Call{Session: "s1", Tool: "Edit", ProjectDir: "/repo", CWD: "/repo", FilePath: file}
}

func bashCall(command string) Call {
	return Call{Session: "s1", Tool: "Bash", ProjectDir: "/repo", CWD: "/repo", Command: command}
}

func TestGate_Needed_LoadBeforeTable(t *testing.T) {
	t.Parallel()

	gate := embeddedGate(t)
	testCases := []struct {
		name string
		call Call
		want string
	}{
		{"go test", editCall("/repo/pkg/a_test.go"), "integration-tests"},
		{"dart test", editCall("/repo/lib/src/a_test.dart"), "dart-testing"},
		{"ts test", editCall("/repo/web/a.test.ts"), "ts-testing"},
		{"js test", editCall("/repo/web/a.test.js"), "ts-testing"},
		{"python test", editCall("/repo/app/a_test.py"), "py-testing"},
		{"migration", editCall("/repo/build/migrations/001_init.sql"), "database-persistence"},
		{"schema", editCall("/repo/build/schema/users.sql"), "database-persistence"},
		{"ent schema", editCall("/repo/internal/ent/schema/user.go"), "database-persistence"},
		{"query", editCall("/repo/db/queries/users/get.sql"), "database-persistence"},
		{"bootstrap", editCall("/repo/internal/bootstrap/wire.go"), "app-bootstrap"},
		{"main", editCall("/repo/cmd/api/main.go"), "app-bootstrap"},
		{"nested main", editCall("/repo/cmd/acme/tools/main.go"), "app-bootstrap"},
		{
			"svelte presentation",
			editCall("/repo/web/src/lib/presentation/atoms/Button.svelte"),
			"atomic-design",
		},
		{"Containerfile", editCall("/repo/Containerfile"), "build"},
		{"named Containerfile", editCall("/repo/build/Containerfile.api"), "build"},
		{"containerfile suffix", editCall("/repo/build/api.containerfile"), "build"},
		{"Dockerfile", editCall("/repo/build/Dockerfile.dev"), "build"},
		{"Taskfile", editCall("/repo/Taskfile.yml"), "build"},
		{"golangci", editCall("/repo/tools/.golangci.yaml"), "build"},
		{"git commit", bashCall("go vet ./... && git commit -m x"), "commits"},
		{"git rebase", bashCall("git -C /repo rebase main"), "git-history"},
		{"git reset", bashCall("git reset --hard HEAD~1"), "git-history"},
		{"git filter-branch", bashCall("git filter-branch --msg-filter cat"), "git-history"},
		{"git cherry-pick", bashCall("git cherry-pick --no-commit abc"), "git-history"},
		{
			"heredoc test",
			bashCall("cat > pkg/a_test.go <<'EOF'\npackage a\nEOF"),
			"integration-tests",
		},
		{
			"redirect migration",
			bashCall("echo x >> build/migrations/2.sql"),
			"database-persistence",
		},
		{"sed in place", bashCall("sed -i 's/a/b/' pkg/a_test.go"), "integration-tests"},
		{"cp into cmd", bashCall("cp /x/main.go cmd/api/"), "app-bootstrap"},
		{"plain source", editCall("/repo/pkg/a.go"), ""},
		{"plain svelte", editCall("/repo/web/src/routes/+page.svelte"), ""},
		{"outside the project", editCall("/elsewhere/a_test.go"), ""},
		{"read-only bash", bashCall("go test ./... && git log"), ""},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			need, _ := gate.Needed(testCase.call)
			if need.Skill != testCase.want {
				t.Fatalf("Needed() skill = %q, want %q (%+v)", need.Skill, testCase.want, need)
			}
		})
	}
}

func TestGate_Needed_Conditions(t *testing.T) {
	t.Parallel()

	off, warn := hookcfg.ModeOff, hookcfg.ModeWarn
	testCases := []struct {
		name     string
		edit     func(gate *Gate)
		call     Call
		want     hookcfg.Mode
		wantText string
	}{
		{
			name: "deny by default", call: editCall("/repo/a_test.go"),
			want: hookcfg.ModeDeny, wantText: "integration-tests",
		},
		{
			name: "warn per skill", call: editCall("/repo/a_test.go"), want: warn,
			edit: func(gate *Gate) {
				gate.Config.Skills = map[string]hookcfg.SkillChoice{
					"integration-tests": {Mode: warn},
				}
			},
		},
		{
			name: "off globally", call: editCall("/repo/a_test.go"),
			edit: func(gate *Gate) { gate.Config.Mode = off },
		},
		{
			name: "skill not installed", call: editCall("/repo/a_test.go"),
			edit: func(gate *Gate) { gate.Installed = func(string) bool { return false } },
		},
		{
			name: "already loaded", call: editCall("/repo/a_test.go"),
			edit: func(gate *Gate) {
				_ = gate.Store.Save("s1", "", State{Loaded: []string{"integration-tests"}})
			},
		},
		{
			name: "loaded by another agent does not count", want: hookcfg.ModeDeny,
			call: editCall("/repo/a_test.go"), wantText: "integration-tests",
			edit: func(gate *Gate) {
				_ = gate.Store.Save("s1", "other", State{Loaded: []string{"integration-tests"}})
			},
		},
		{name: "agent without the Skill tool", call: Call{
			Session: "s1", AgentID: "a1", AgentType: "acme-reviewer", Tool: "Write",
			ProjectDir: "/repo", FilePath: "/repo/a_test.go",
		}},
		{name: "per-call host", call: Call{
			Session: "s1", Tool: "Write", ProjectDir: "/repo", FilePath: "/repo/a_test.go",
			PerCall: true,
		}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			gate := embeddedGate(t)
			if testCase.edit != nil {
				testCase.edit(&gate)
			}
			need, found := gate.Needed(testCase.call)
			if found != (testCase.want != "") || need.Mode != testCase.want {
				t.Fatalf("Needed() = %+v, %v, want mode %q", need, found, testCase.want)
			}
			if !strings.Contains(need.Reason, testCase.wantText) {
				t.Fatalf("reason %q does not name %q", need.Reason, testCase.wantText)
			}
		})
	}
}
