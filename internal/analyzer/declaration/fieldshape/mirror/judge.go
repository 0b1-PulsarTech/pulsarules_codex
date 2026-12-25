package mirror

import (
	"path"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/layerrole"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

type Place struct {
	Module   string
	Path     string
	Name     string
	Line     int
	Language language.ID
}

type Side struct {
	Place
	Package string
	Items   map[string]string
}

func (side Side) Ref() syntax.TypeRef {
	return syntax.TypeRef{Package: side.Package, Name: side.Name}
}

type Judge struct {
	cfg        Settings
	flows      *Flows
	table      layerrole.Table
	configured layerrole.Table
	minShared  int
}

func NewJudge(cfg Settings, flows *Flows, minShared int) Judge {
	return Judge{
		cfg: cfg, flows: flows, table: cfg.Table(), configured: cfg.configuredTable(),
		minShared: minShared,
	}
}

func (judge Judge) Intended(left, right Side, shared map[string]bool) bool {
	if judge.cfg.SkipComponentProps && componentProps(left, right) {
		return true
	}
	subset := Subset(left, right) || Subset(right, left)
	if subset && !isStem(left.Name, right.Name, judge.cfg.Suffixes) {
		return false
	}
	return judge.byIntent(left, right, shared)
}

func (judge Judge) byIntent(left, right Side, shared map[string]bool) bool {
	return judge.cfg.SkipRoleSuffix && judge.stemOrOneSided(left, right) ||
		judge.cfg.SkipConverted && judge.flows.Converted(left.Ref(), right.Ref()) ||
		judge.cfg.SkipPort && !sameDir(left, right) && judge.flows.Port(left.Ref(), right.Ref()) ||
		judge.cfg.SkipLayer && judge.layersDiffer(left, right) ||
		judge.cfg.SkipBookkeeping && judge.onlyBookkeeping(shared)
}

func componentProps(left, right Side) bool {
	return left.Language == language.Svelte && right.Language == language.Svelte &&
		(left.Name == "Props" || right.Name == "Props")
}

func (judge Judge) layersDiffer(left, right Side) bool {
	first, second := layerrole.Of(left.Path, judge.table), layerrole.Of(right.Path, judge.table)
	return layered(first) && layered(second) && first != second
}

func (judge Judge) CrossesBoundary(left, right Side) bool {
	if !judge.cfg.SkipBoundary {
		return false
	}
	first, second := judge.boundaryRole(left.Path), judge.boundaryRole(right.Path)
	return insideBoundary(first) && outsideBoundary(second) ||
		insideBoundary(second) && outsideBoundary(first)
}

func (judge Judge) boundaryRole(file string) layerrole.Role {
	if role := layerrole.Of(file, judge.configured); role != layerrole.RoleUnknown {
		return role
	}
	// The outermost domain, infra or transport folder names the side; inner folders do not.
	for segment := range strings.SplitSeq(path.Dir(file), "/") {
		switch segment {
		case "domain":
			return layerrole.RoleDomain
		case "infra":
			return layerrole.RoleProvider
		case "transport":
			return layerrole.RoleTransport
		}
	}
	return layerrole.Of(file, judge.table)
}

func insideBoundary(role layerrole.Role) bool {
	return role == layerrole.RoleDomain || role == layerrole.RoleUsecase
}

func outsideBoundary(role layerrole.Role) bool {
	return slices.Contains([]layerrole.Role{
		layerrole.RoleTransport, layerrole.RolePersistence, layerrole.RoleProvider,
	}, role)
}

func layered(role layerrole.Role) bool {
	return insideBoundary(role) || outsideBoundary(role)
}
