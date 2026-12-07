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

type Rule struct {
	Role     Role
	Patterns []string
}

type Table []Rule

func Of(file string, table Table) Role {
	segments := strings.Split(path.Dir(strings.ReplaceAll(file, "\\", "/")), "/")
	for end := len(segments); end > 0; end-- {
		for _, rule := range table {
			if slices.ContainsFunc(rule.Patterns, func(pattern string) bool {
				return endsWith(segments[:end], pattern)
			}) {
				return rule.Role
			}
		}
	}
	return RoleUnknown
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
