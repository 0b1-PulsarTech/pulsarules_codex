package hook

import (
	"cmp"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/hookcfg"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/asynccheck"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/dialect"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/profile"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/review"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/steer"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/throwsite"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/trigger"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/projectfacts"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs"
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge/templates"
)

type worktree interface {
	Root() string
	WorktreeStatus() (vcs.Status, error)
}

type Dispatcher struct {
	templates     templates.Set
	logger        *slog.Logger
	index         *knowledge.Index
	router        *fileRouter
	throws        *throwsite.Scanner
	out           io.Writer
	output        *dialect.Output
	dialect       string
	errOut        io.Writer
	projectDir    string
	facts         trigger.Facts
	steer         *steer.Steerer
	outcome       stopOutcome
	reminders     []review.Reminder
	skillMemo     map[string][]string
	trackerServer string
	profile       profile.Name
	governance    func(root string, status vcs.Status) review.Findings
	open          func(dir string) (worktree, error)
	reviews       review.Set
	spawnCheck    func(job asynccheck.Job) error
	ledger        review.Ledger
}

type Deps struct {
	Templates     templates.Set
	Logger        *slog.Logger
	Index         *knowledge.Index
	Out           io.Writer
	ErrOut        io.Writer
	ProjectDir    string
	SkillsDir     string
	MCPConfig     string
	Resolver      func() *projectfacts.Resolver
	TrackerServer string
	Dialect       string
	Profile       profile.Name
	Governance    func(root string, status vcs.Status) review.Findings
	Reviews       review.Set
	SpawnCheck    func(job asynccheck.Job) error
}

func NewDispatcher(deps Deps) *Dispatcher {
	out, errOut := cmp.Or(deps.Out, io.Writer(os.Stdout)), cmp.Or(deps.ErrOut, io.Writer(os.Stderr))
	governance := deps.Governance
	if governance == nil {
		governance = func(string, vcs.Status) review.Findings { return review.Findings{} }
	}
	logger := deps.Logger
	if logger == nil {
		logger = slog.New(slog.DiscardHandler)
	}
	facts := newFactSet(deps)
	return &Dispatcher{
		templates:     deps.Templates,
		logger:        logger,
		index:         deps.Index,
		router:        newFileRouter(deps.Index),
		throws:        throwsite.New(),
		out:           out,
		output:        dialect.NewOutput(deps.Dialect),
		dialect:       deps.Dialect,
		errOut:        errOut,
		projectDir:    deps.ProjectDir,
		facts:         facts,
		steer:         newSteerer(deps, facts),
		trackerServer: trackerServer(deps.TrackerServer),
		governance:    governance,
		open:          func(dir string) (worktree, error) { return vcs.Open(dir) },
		reviews:       deps.Reviews,
		spawnCheck:    deps.SpawnCheck,
		profile:       deps.Profile,
	}
}

func noProjectDirNotice(hookPayload) (trigger.Emission, error) {
	return trigger.Emission{Text: "pulsarules_codex: hook ran with no project dir resolved; " +
		"reinstall the hook (pulsarules_cli install) so it exports PULSARULES_PROJECT_DIR"}, nil
}

const stopGovernanceDeadline = 60 * time.Second

type governanceResult struct {
	block    string
	count    int
	timedOut bool
}

func (disp *Dispatcher) governanceWithin(
	in hookPayload,
	root string,
	status vcs.Status,
	entered time.Time,
) governanceResult {
	// The host discards output past its timeout, so the budget runs from Stop entry.
	remaining := stopGovernanceDeadline - time.Since(entered)
	if remaining <= 0 {
		return governanceResult{block: governanceTimeoutNotice(), timedOut: true}
	}
	// The host/claude test keeps the rendered Stop timeout above this deadline by a margin.
	found, finished := review.Within(remaining, func() review.Findings {
		return disp.governance(root, status)
	})
	if !finished {
		return governanceResult{block: governanceTimeoutNotice(), timedOut: true}
	}
	return governanceResult{block: disp.newsOf(in, found), count: found.Total}
}

func governanceTimeoutNotice() string {
	return fmt.Sprintf(
		"Governance did not finish within %ds; run `pulsarules_cli governance` "+
			"before committing (the git hooks still check).\n",
		int(stopGovernanceDeadline/time.Second),
	)
}

type factSet struct{ resolver func() *projectfacts.Resolver }

func newFactSet(deps Deps) factSet {
	if deps.Resolver != nil {
		return factSet{resolver: deps.Resolver}
	}
	return factSet{resolver: sync.OnceValue(func() *projectfacts.Resolver {
		in := projectfacts.InputsFor(deps.ProjectDir, projectfacts.Env{SkillsDir: deps.SkillsDir})
		in.MCPFiles = append(in.MCPFiles, filepath.SplitList(deps.MCPConfig)...)
		return projectfacts.New(in)
	})}
}

func (set factSet) HasLanguage(id language.ID) bool { return set.resolver().HasLanguage(id) }

func (set factSet) MCPName(command string) (string, bool) {
	return set.resolver().MCP().ForCommand(command)
}

func (set factSet) Hooks() hookcfg.Entry { return set.resolver().Hooks() }

func (set factSet) HasMCP(name string) bool { return set.resolver().MCP().Has(name) }

func (set factSet) SkillInstalled(id string) bool { return set.resolver().Skills().Installed(id) }

func (disp *Dispatcher) steeredTo(in hookPayload) {
	newSessionTracker(in.SessionID).Steered(
		trigger.AgentKey(in.Agent()), "mcp__"+disp.lspServer()+"__",
	)
}
