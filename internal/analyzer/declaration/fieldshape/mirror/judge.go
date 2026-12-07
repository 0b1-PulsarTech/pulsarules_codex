package mirror

import (
	"path"
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/layerrole"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

type Side struct {
	Path    string
	Package string
	Name    string
	Items   map[string]string
}

func (side Side) Ref() syntax.TypeRef {
	return syntax.TypeRef{Package: side.Package, Name: side.Name}
}

type Judge struct {
	cfg       Settings
	flows     *Flows
	table     layerrole.Table
	minShared int
}

func NewJudge(cfg Settings, flows *Flows, minShared int) Judge {
	return Judge{cfg: cfg, flows: flows, table: cfg.Table(), minShared: minShared}
}

func (judge Judge) Intended(left, right Side, shared map[string]bool) bool {
	subset := sameDir(left, right) && (covers(left, right) || covers(right, left))
	stem := isStem(left.Name, right.Name, judge.cfg.Suffixes)
	if subset && !stem {
		return false
	}
	return judge.cfg.SkipRoleSuffix && judge.stemOrOneSided(left, right) ||
		judge.cfg.SkipConverted && judge.flows.Converted(left.Ref(), right.Ref()) ||
		judge.cfg.SkipPort && !sameDir(left, right) && judge.flows.Port(left.Ref(), right.Ref()) ||
		judge.cfg.SkipLayer && judge.layersDiffer(left, right) ||
		judge.cfg.SkipBookkeeping && judge.onlyBookkeeping(shared)
}

func sameDir(left, right Side) bool { return path.Dir(left.Path) == path.Dir(right.Path) }

func covers(big, small Side) bool {
	for name, ident := range small.Items {
		if big.Items[name] != ident {
			return false
		}
	}
	return true
}

func (judge Judge) layersDiffer(left, right Side) bool {
	first, second := layerrole.Of(left.Path, judge.table), layerrole.Of(right.Path, judge.table)
	return layered(first) && layered(second) && first != second
}

func layered(role layerrole.Role) bool {
	return slices.Contains([]layerrole.Role{
		layerrole.RoleDomain, layerrole.RoleUsecase, layerrole.RoleTransport,
		layerrole.RolePersistence, layerrole.RoleProvider,
	}, role)
}
