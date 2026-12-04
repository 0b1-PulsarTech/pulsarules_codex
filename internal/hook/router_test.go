package hook

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/dialect"
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge/templates"
)

func fakeRouterIndex(t *testing.T) *knowledge.Index {
	t.Helper()
	idx, err := knowledge.NewIndex([]knowledge.Skill{
		{
			ID:        "go-style",
			Languages: []string{"go"},
			Triggers:  []string{"writing or editing any .go file"},
		},
		{
			ID:        "errors-logging",
			Languages: []string{"go"},
			Triggers:  []string{"returning / wrapping / mapping an error"},
		},
		{
			ID:        "code-placement",
			Languages: []string{"go"},
			Triggers:  []string{"deciding where a file or package belongs"},
		},
		{ID: "dart-style", Languages: []string{"dart"}},
		{ID: "dart-errors", Languages: []string{"dart"}},
		{ID: "dart-testing", Languages: []string{"dart"}},
		{ID: "ts-errors", Languages: []string{"typescript", "javascript", "svelte"}},
		{
			ID:        "ts-style",
			Languages: []string{"typescript", "javascript", "svelte"},
			Triggers:  []string{"writing or editing any .ts, .tsx, .js, .mjs or .svelte file"},
		},
		{ID: "ts-testing", Languages: []string{"typescript", "javascript", "svelte"}},
		{
			ID:        "py-style",
			Languages: []string{"python"},
			Triggers:  []string{"writing or editing any .py file"},
		},
		{ID: "py-testing", Languages: []string{"python"}},
		{
			ID:       "code-minimalism",
			Triggers: []string{"writing or editing any function/method body"},
		},
		{
			ID:       "database-persistence",
			Triggers: []string{"writing a .sql query or generating migrations"},
		},
		{
			ID:        "integration-tests",
			Languages: []string{"go"},
			Triggers:  []string{"writing unit tests for business logic"},
		},
	})
	if err != nil {
		t.Fatalf("NewIndex: %v", err)
	}
	idx.Router = knowledge.RouterSpec{
		Baseline: knowledge.RouterBaseline{
			Always: []knowledge.RouterBaselineEntry{
				{Skill: "go-style"},
				{Skill: "errors-logging"},
				{Skill: "code-placement"},
				{Skill: "code-minimalism"},
				{Skill: "dart-style"},
				{Skill: "dart-errors"},
				{Skill: "ts-errors"},
				{Skill: "ts-style"},
				{Skill: "py-style"},
			},
		},
		Dispatch: []knowledge.RouterDispatchRow{
			{Signal: "Any test work", Skills: []string{"integration-tests"}},
			{Signal: "Writing or editing a _test.dart file", Skills: []string{"dart-testing"}},
			{
				Signal: "Writing or editing a .test.ts or .test.js file",
				Skills: []string{"ts-testing"},
			},
			{Signal: "Writing or editing a _test.py file", Skills: []string{"py-testing"}},
		},
	}
	return idx
}

func goBaseline() []string {
	return []string{"go-style", "errors-logging", "code-placement", "code-minimalism"}
}

func TestRouterSkillsForFile(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name     string
		filePath string
		want     []string
	}{
		{"go file routes the Go baseline", "pkg/foo.go", goBaseline()},
		{
			"go test file adds integration-tests",
			"pkg/foo_test.go",
			append(goBaseline(), "integration-tests"),
		},
		{
			"dart file routes the Dart baseline", "lib/a.dart",
			[]string{"code-minimalism", "dart-style", "dart-errors"},
		},
		{
			"svelte file routes ts-errors",
			"src/A.svelte",
			[]string{"code-minimalism", "ts-errors", "ts-style"},
		},
		{
			"ts file routes the TS baseline",
			"src/a.ts",
			[]string{"code-minimalism", "ts-errors", "ts-style"},
		},
		{
			"mjs file routes the TS baseline",
			"src/a.mjs",
			[]string{"code-minimalism", "ts-errors", "ts-style"},
		},
		{
			"ts test file adds ts-testing", "src/a.test.ts",
			[]string{"code-minimalism", "ts-errors", "ts-style", "ts-testing"},
		},
		{"py file routes py-style", "app/a.py", []string{"code-minimalism", "py-style"}},
		{
			"py test file adds py-testing", "app/a_test.py",
			[]string{"code-minimalism", "py-style", "py-testing"},
		},
		{"sql file routes database-persistence", "query.sql", []string{"database-persistence"}},
		{"unmatched extension routes nothing", "README.md", nil},
		{"extensionless file routes nothing", "Makefile", nil},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			router := newFileRouter(fakeRouterIndex(t))
			got := router.SkillsForFile(testCase.filePath)
			if !sameSet(got, testCase.want) {
				t.Fatalf("SkillsForFile(%q) = %v, want %v", testCase.filePath, got, testCase.want)
			}
		})
	}
}

func TestRouterRoutes(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name     string
		router   *fileRouter
		filePath string
		want     bool
	}{
		{"go file", newFileRouter(fakeRouterIndex(t)), "pkg/foo.go", true},
		{"sql file", newFileRouter(fakeRouterIndex(t)), "query.sql", true},
		{"ts file routes by its trigger", newFileRouter(fakeRouterIndex(t)), "src/a.ts", true},
		{"tsx file routes by its trigger", newFileRouter(fakeRouterIndex(t)), "src/A.tsx", true},
		{"js file routes by its trigger", newFileRouter(fakeRouterIndex(t)), "src/a.js", true},
		{
			"svelte file routes by its trigger",
			newFileRouter(fakeRouterIndex(t)),
			"src/A.svelte",
			true,
		},
		{"py file routes by its trigger", newFileRouter(fakeRouterIndex(t)), "app/a.py", true},
		{"dart file has no trigger", newFileRouter(fakeRouterIndex(t)), "lib/a.dart", false},
		{"markdown", newFileRouter(fakeRouterIndex(t)), "README.md", false},
		{"extensionless file", newFileRouter(fakeRouterIndex(t)), "Makefile", false},
		{"go file with no baseline", newFileRouter(&knowledge.Index{}), "pkg/foo.go", false},
		{"nil index", newFileRouter(nil), "pkg/foo.go", false},
		{"nil router", nil, "pkg/foo.go", false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			if got := testCase.router.Routes(testCase.filePath); got != testCase.want {
				t.Fatalf("Routes(%q) = %v, want %v", testCase.filePath, got, testCase.want)
			}
		})
	}
}

func TestRouterSkillsForFile_NilIndex(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		router *fileRouter
	}{
		{"nil index", newFileRouter(nil)},
		{"nil router", nil},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			if got := testCase.router.SkillsForFile("pkg/foo.go"); got != nil {
				t.Fatalf("SkillsForFile = %v, want nil", got)
			}
		})
	}
}

func sameSet(got, want []string) bool {
	if len(got) != len(want) {
		return false
	}
	gotSorted := slices.Clone(got)
	wantSorted := slices.Clone(want)
	slices.Sort(gotSorted)
	slices.Sort(wantSorted)
	return slices.Equal(gotSorted, wantSorted)
}

func TestEmitPostSkill(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		skill string
		want  bool
	}{
		{"bare router skill", "project-router", true},
		{"plugin-qualified router skill", "acme:project-router", true},
		{"another skill", "go-style", false},
		{"no skill name", "", false},
		{"name that merely ends like the router", "my-project-router", false},
		{"name that merely starts like the router", "project-router-extra", false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			id := uniqueSessionID(t)
			disp, _ := dispatchCapture(Deps{})
			_ = disp.Dispatch("post-skill", fmt.Appendf(
				nil,
				`{"session_id":%q,"tool_name":"Skill","tool_input":{"skill":%q}}`,
				id,
				testCase.skill,
			))
			if got := newSessionTracker(id).SessionHas("router-loaded"); got != testCase.want {
				t.Errorf("router-loaded = %v, want %v", got, testCase.want)
			}
		})
	}
}

type reminderStep struct {
	mode         string
	file         string
	wantReminder bool
	wantPreEdit  bool
}

type reminderCase struct {
	name    string
	dialect string
	steps   []reminderStep
}

func reminderCases() []reminderCase {
	const skill = "post-skill"
	return []reminderCase{
		{"first routed edit reminds", "", []reminderStep{
			{mode: "pre-edit", file: "a.go", wantReminder: true, wantPreEdit: true},
		}},
		{"unrouted file neither reminds nor spends the turn", "", []reminderStep{
			{mode: "pre-edit", file: "notes.txt"},
			{mode: "pre-edit", file: "a.go", wantReminder: true, wantPreEdit: true},
		}},
		{"router loaded silences it", "", []reminderStep{
			{mode: skill},
			{mode: "pre-edit", file: "a.go", wantPreEdit: true},
		}},
		{"second edit in the turn does not repeat it", "", []reminderStep{
			{mode: "pre-edit", file: "a.go", wantReminder: true, wantPreEdit: true},
			{mode: "pre-edit", file: "b.go", wantPreEdit: true},
		}},
		{"a new turn repeats it, even for a file already announced", "", []reminderStep{
			{mode: "pre-edit", file: "a.go", wantReminder: true, wantPreEdit: true},
			{mode: "user-prompt"},
			{mode: "pre-edit", file: "a.go", wantReminder: true},
		}},
		{"loading the router stays loaded across turns", "", []reminderStep{
			{mode: skill},
			{mode: "user-prompt"},
			{mode: "pre-edit", file: "a.go", wantPreEdit: true},
		}},
		{"codex has no skill tool and reminds once per turn", dialect.Codex, []reminderStep{
			{mode: "pre-edit", file: "a.go", wantReminder: true, wantPreEdit: true},
			{mode: "pre-edit", file: "b.go", wantPreEdit: true},
		}},
	}
}

func TestEmitRouterReminder(t *testing.T) {
	t.Parallel()

	testCases := reminderCases()
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			id := uniqueSessionID(t)
			disp, out := dispatchCapture(Deps{Index: preEditIndex(t), Dialect: testCase.dialect})
			for idx, step := range testCase.steps {
				out.Reset()
				_ = disp.Dispatch(step.mode, fmt.Appendf(nil,
					`{"session_id":%q,"tool_input":{"file_path":%q,"skill":"project-router"}}`,
					id, step.file))
				if step.mode != "pre-edit" {
					continue
				}
				text := out.String()
				if got := strings.Contains(text, "router reminder text"); got != step.wantReminder {
					t.Errorf(
						"step %d reminder = %v, want %v:\n%s",
						idx,
						got,
						step.wantReminder,
						text,
					)
				}
				if got := strings.Contains(
					text,
					"pre-edit reminder text",
				); got != step.wantPreEdit {
					t.Errorf(
						"step %d pre-edit text = %v, want %v:\n%s",
						idx,
						got,
						step.wantPreEdit,
						text,
					)
				}
			}
		})
	}
}

func TestEmitRouterReminder_ComesBeforePreEditText(t *testing.T) {
	t.Parallel()

	disp, out := dispatchCapture(Deps{Index: preEditIndex(t)})
	_ = disp.Dispatch("pre-edit", fmt.Appendf(nil,
		`{"session_id":%q,"tool_input":{"file_path":"a.go"}}`, uniqueSessionID(t)))

	text := extractContext(t, out.String())
	if reminder, preEdit := strings.Index(text, "router reminder text"),
		strings.Index(text, "pre-edit reminder text"); reminder < 0 || reminder > preEdit {
		t.Errorf(
			"reminder at %d, pre-edit at %d, want the reminder first:\n%s",
			reminder,
			preEdit,
			text,
		)
	}
}

func routedPreEdit() []hookPayload {
	var in hookPayload
	in.ToolInput.FilePath = "a.go"
	return []hookPayload{in}
}

func TestEmitRouterReminder_MissingTemplate(t *testing.T) {
	t.Parallel()

	disp, _ := dispatchCapture(
		Deps{Templates: templates.New(fstest.MapFS{}), Index: preEditIndex(t)},
	)
	session := newSessionTracker(uniqueSessionID(t))
	if err := disp.run(session, "pre-edit", routedPreEdit()); err == nil {
		t.Error("pre-edit with no template = nil, want an error")
	}
}

func TestEmitRouterReminder_MissingTemplateKeepsTheGate(t *testing.T) {
	t.Parallel()

	disp, _ := dispatchCapture(
		Deps{Templates: templates.New(fstest.MapFS{}), Index: preEditIndex(t)},
	)
	session := newSessionTracker(uniqueSessionID(t))
	_ = disp.run(session, "pre-edit", routedPreEdit())
	if session.TurnHas("router-reminder") {
		t.Error("failed read claimed the turn gate, the reminder is lost for the turn")
	}
}
