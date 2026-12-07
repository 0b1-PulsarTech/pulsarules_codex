package layerrole

import (
	"fmt"
	"slices"
	"strings"
)

func words(role Role, list string) Rule {
	return Rule{Role: role, Patterns: strings.Fields(list)}
}

func Default() Table {
	return Table{
		words(RolePersistence,
			"repo repos repository repositories persistence db database store stores "+
				"storage pg postgres sqlite mongo migrations *repo *store"),
		words(RoleTransport,
			"transport http rest grpc api handler handlers controllers inbound web "+
				"server routes contract ws rpc *api *http"),
		words(RoleProvider,
			"provider providers client clients gateway gateways adapter adapters "+
				"integrations engines infra external sinks sink outbound eventpublish"),
		words(RoleConfig,
			"config configs bootstrap cmd conf bootconfig infraconf wiring setup"),
		words(RoleUsecase,
			"usecase usecases application services service worker workers"),
		words(RoleDomain,
			"domain entities entity model models core domain/*ent"),
	}
}

func Override(base Table, entries []string) (table Table, problems []string) {
	table = slices.Clone(base)
	for _, entry := range entries {
		role, patterns, err := parseEntry(entry, table)
		if err != nil {
			problems = append(problems, err.Error())
			continue
		}
		for idx := range table {
			if table[idx].Role == role {
				table[idx].Patterns = patterns
			}
		}
	}
	return table, problems
}

func parseEntry(entry string, table Table) (Role, []string, error) {
	name, list, found := strings.Cut(entry, "=")
	if !found {
		return "", nil, fmt.Errorf("layer_roles entry %q: want role=seg1,seg2", entry)
	}
	role := Role(strings.TrimSpace(name))
	if !slices.ContainsFunc(table, func(rule Rule) bool { return rule.Role == role }) {
		return "", nil, fmt.Errorf("layer_roles entry %q: unknown role %q", entry, role)
	}
	var patterns []string
	for part := range strings.SplitSeq(list, ",") {
		if trimmed := strings.TrimSpace(part); trimmed != "" {
			patterns = append(patterns, trimmed)
		}
	}
	if len(patterns) == 0 {
		return "", nil, fmt.Errorf("layer_roles entry %q: no segments", entry)
	}
	return role, patterns, nil
}
