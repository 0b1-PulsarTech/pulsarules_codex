package mirror

import "github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"

type Role string

const (
	RoleTarget    Role = "target"
	RoleValue     Role = "value"
	RoleArgument  Role = "argument"
	RoleObject    Role = "object"
	RoleContainer Role = "container"
	RoleKey       Role = "key"
	RoleChannel   Role = "channel"
	RoleFunction  Role = "function"
)

type point struct {
	role        Role
	then, other syntax.Part
}

func (spot point) isSame(other point) bool {
	return spot.then.Text == other.then.Text && spot.other.Text == other.other.Text
}

func distinct(points []point) []point {
	var kept []point
	for _, spot := range points {
		if len(kept) == 0 || !spot.isSame(kept[0]) {
			kept = append(kept, spot)
		}
	}
	return kept
}

func pointOf(then, other []syntax.Part) (point, bool) {
	points := make([]point, 0, len(then))
	for idx := range then {
		found, ok := statement(then[idx], other[idx])
		if !ok {
			return point{}, false
		}
		if len(points) > 0 && len(found) > 0 && points[0].role != found[0].role {
			return point{}, false
		}
		points = append(points, found...)
	}
	points = distinct(points)
	if len(points) != 1 {
		return point{}, false
	}
	return points[0], true
}

func statement(then, other syntax.Part) ([]point, bool) {
	if then.Text == other.Text {
		return nil, true
	}
	if then.Kind != other.Kind || then.Name != other.Name || len(then.Parts) != len(other.Parts) {
		return nil, false
	}
	switch then.Kind {
	case syntax.PartAssign:
		if isAppend(then) && isAppend(other) && then.Parts[0].Text == other.Parts[0].Text {
			return statement(then.Parts[1], other.Parts[1])
		}
		if then.Parts[0].Text == other.Parts[0].Text {
			return []point{{role: RoleValue, then: then.Parts[1], other: other.Parts[1]}}, true
		}
		return each(then, other, RoleTarget, RoleValue), true
	case syntax.PartStep:
		return each(then, other, RoleTarget), true
	case syntax.PartSend:
		return each(then, other, RoleChannel, RoleArgument), true
	case syntax.PartWrap:
		return statement(then.Parts[0], other.Parts[0])
	case syntax.PartCall:
		return callPoints(then, other), true
	}
	return nil, false
}

func each(then, other syntax.Part, roles ...Role) []point {
	points := make([]point, 0, len(roles))
	for idx, role := range roles {
		points = append(points, compare(then.Parts[idx], other.Parts[idx], role)...)
	}
	return distinct(points)
}

func compare(then, other syntax.Part, role Role) []point {
	if then.Text == other.Text {
		return nil
	}
	whole := []point{{role: role, then: then, other: other}}
	if then.Kind != other.Kind || then.Name != other.Name ||
		len(then.Parts) != len(other.Parts) || len(then.Parts) == 0 {
		return whole
	}
	var points []point
	switch then.Kind {
	case syntax.PartMember:
		points = each(then, other, RoleObject)
	case syntax.PartIndex:
		points = each(then, other, RoleContainer, RoleKey)
	case syntax.PartCall:
		points = callPoints(then, other)
	default:
		for idx := range then.Parts {
			points = append(points, compare(then.Parts[idx], other.Parts[idx], role)...)
		}
		points = distinct(points)
	}
	if len(points) == 1 {
		return points
	}
	return whole
}

func callPoints(then, other syntax.Part) []point {
	points := compare(then.Parts[0], other.Parts[0], RoleFunction)
	for idx := 1; idx < len(then.Parts); idx++ {
		points = append(points, compare(then.Parts[idx], other.Parts[idx], RoleArgument)...)
	}
	return distinct(points)
}

func isAppend(part syntax.Part) bool {
	if part.Kind != syntax.PartAssign || part.Parts[1].Kind != syntax.PartCall {
		return false
	}
	call := part.Parts[1].Parts
	return len(call) > 1 && call[0].Text == "append" && call[1].Text == part.Parts[0].Text
}
