package filerole

import "slices"

const (
	rolePorts  = "ports"
	roleErrors = "errors"
	roleModels = "models"
)

func readRoles(names []string) (active map[string]bool, unknown []string) {
	known := []string{rolePorts, roleErrors, roleModels}
	active = make(map[string]bool, len(names))
	for _, name := range names {
		if !slices.Contains(known, name) {
			unknown = append(unknown, name)
			continue
		}
		active[name] = true
	}
	return active, unknown
}
