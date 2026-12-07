package layerrole

import (
	"path"
	"slices"
	"strings"
)

type Role string

const (
	RoleDomain      Role = "domain"
	RoleUsecase     Role = "usecase"
	RoleTransport   Role = "transport"
	RolePersistence Role = "persistence"
	RoleProvider    Role = "provider"
	RoleConfig      Role = "config"
	RoleUnknown     Role = "unknown"
)

type Order string

const (
	OrderDeepest    Order = "deepest"
	OrderShallowest Order = "shallowest"
)

type Rule struct {
	Role     Role
	Rank     int
	Patterns []string
}

type Table []Rule

func Of(file string, table Table) Role {
	dir := path.Dir(strings.ReplaceAll(file, "\\", "/"))
	rule, found := Find(strings.Split(dir, "/"), table, OrderDeepest)
	if !found {
		return RoleUnknown
	}
	return rule.Role
}

func Find(segments []string, table Table, order Order) (Rule, bool) {
	for step := range segments {
		end := step + 1
		if order == OrderDeepest {
			end = len(segments) - step
		}
		for _, rule := range table {
			if slices.ContainsFunc(rule.Patterns, func(pattern string) bool {
				return endsWith(segments[:end], pattern)
			}) {
				return rule, true
			}
		}
	}
	return Rule{}, false
}

func endsWith(segments []string, pattern string) bool {
	parts := strings.Split(pattern, "/")
	if len(parts) > len(segments) {
		return false
	}
	tail := segments[len(segments)-len(parts):]
	for idx, part := range parts {
		if ok, err := path.Match(part, tail[idx]); err != nil || !ok {
			return false
		}
	}
	return true
}
