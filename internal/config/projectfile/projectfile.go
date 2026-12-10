package projectfile

import (
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/gatecfg"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/hookcfg"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/projectfile/strictyaml"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/spendcfg"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/subagentcfg"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/ordered"
)

const (
	Name             = ".pulsarules.yaml"
	SupportedVersion = 1
)

type Rules struct {
	AnalyzerIDs      []string
	ReservedIDs      []string
	Params           map[string]pass.ParamSchema
	DelegatedFormats []string
	AnyAnalyzer      bool
}

type File struct {
	Path    string   `yaml:"-"`
	Sources []string `yaml:"-"`
	// PersonalOff lists analyzers the user layer switches off everywhere an override does not
	// enable them again; set by the loader, never read from a file.
	PersonalOff      []string                 `yaml:"-"`
	Version          int                      `yaml:"version"`
	Preset           string                   `yaml:"preset"`
	Layout           string                   `yaml:"layout"`
	Policy           PolicyEntry              `yaml:"policy"`
	Errors           ErrorsEntry              `yaml:"errors"`
	MCP              MCPEntry                 `yaml:"mcp"`
	IncludeGenerated *bool                    `yaml:"include_generated"`
	SkipDirs         []string                 `yaml:"skip_dirs"`
	Tests            []string                 `yaml:"tests"`
	Analyzers        map[string]AnalyzerEntry `yaml:"analyzers"`
	Overrides        []OverrideEntry          `yaml:"overrides"`
	Delegated        []DelegatedEntry         `yaml:"delegated"`
	Languages        []string                 `yaml:"languages"`
	ExcludeLanguages []string                 `yaml:"exclude_languages"`
	LanguageDepth    *int                     `yaml:"language_depth"`
	Hooks            hookcfg.Entry            `yaml:"hooks"`
	Subagents        subagentcfg.Entry        `yaml:"subagents"`
	Gate             gatecfg.Entry            `yaml:"gate"`
	Spend            spendcfg.Entry           `yaml:"spend"`
}

type PolicyEntry struct {
	CommitGate    string `yaml:"commit_gate"`
	GeneratedCode string `yaml:"generated_code"`
	TagMove       string `yaml:"tag_move"`
}

type ErrorsEntry struct {
	ResultForm string `yaml:"result_form"`
}

type AnalyzerEntry struct {
	Enabled  *bool          `yaml:"enabled"`
	Severity string         `yaml:"severity"`
	Params   map[string]any `yaml:"params"`
	Reason   string         `yaml:"reason"`
}

type OverrideEntry struct {
	Files     []string                 `yaml:"files"`
	Analyzers map[string]AnalyzerEntry `yaml:"analyzers"`
}

type DelegatedEntry struct {
	ID          string   `yaml:"id"`
	Dir         string   `yaml:"dir"`
	Format      string   `yaml:"format"`
	Rule        string   `yaml:"rule"`
	Run         []string `yaml:"run"`
	Exits       []int    `yaml:"exits"`
	MinSeverity string   `yaml:"min_severity"`
	// Never read from a file; the loader lifts it for a layer the user owns.
	Trust      pass.CommandTrust `yaml:"-"`
	TrustFault string            `yaml:"-"`
}

func Parse(path string, content []byte, rules Rules) (*File, error) {
	doc, err := strictyaml.Decode[File](path, content)
	if err != nil {
		return nil, err
	}
	if doc.Value != nil {
		doc.Value.Path = path
		// Fail closed: every parsed command waits for a layer or a trust record to vouch for it.
		doc.Value.MarkTrust(pass.TrustPending)
		doc.Value.check(rules, doc.Root, doc.Problems)
	}
	if err = doc.Problems.Err(); err != nil {
		return nil, err
	}
	return doc.Value, nil
}

func (file *File) OverlayFacts(base, private *File) {
	file.Languages = base.Languages
	if len(private.Languages) > 0 {
		file.Languages = private.Languages
	}
	file.ExcludeLanguages = ordered.Dedupe(
		slices.Concat(base.ExcludeLanguages, private.ExcludeLanguages),
	)
	file.LanguageDepth = private.LanguageDepth
	if file.LanguageDepth == nil {
		file.LanguageDepth = base.LanguageDepth
	}
	file.Hooks = base.Hooks.Overlaid(private.Hooks)
	file.Subagents = base.Subagents.Overlaid(private.Subagents)
	file.Gate = base.Gate.Overlaid(private.Gate)
	file.Spend = base.Spend.Overlaid(private.Spend)
}

func (file *File) MarkTrust(trust pass.CommandTrust) {
	for idx := range file.Delegated {
		file.Delegated[idx].Trust = trust
	}
	file.Gate.Steps.MarkTrust(trust)
}

func (file *File) Pending() []DelegatedEntry {
	var pending []DelegatedEntry
	for _, entry := range file.Delegated {
		if !entry.Trust.IsRunnable() {
			pending = append(pending, entry)
		}
	}
	for _, step := range file.Gate.Steps.Pending() {
		pending = append(pending, DelegatedEntry{
			ID: gatecfg.IDPrefix + step.ID, Dir: step.Dir, Format: step.Kind, Run: step.Run,
			Rule: step.Fingerprint(), Trust: step.Trust, TrustFault: step.TrustFault,
		})
	}
	return pending
}

func (file *File) MarkTrustFault(fault string) {
	for idx, entry := range file.Delegated {
		if !entry.Trust.IsRunnable() {
			file.Delegated[idx].TrustFault = fault
		}
	}
	file.Gate.Steps.MarkTrustFault(fault)
}

func (file *File) GrantPending() {
	for idx, entry := range file.Delegated {
		if !entry.Trust.IsRunnable() {
			file.Delegated[idx].Trust = pass.TrustGranted
		}
	}
	file.Gate.Steps.GrantPending()
}
