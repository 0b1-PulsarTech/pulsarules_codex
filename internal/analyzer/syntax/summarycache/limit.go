package summarycache

import (
	"math"
	"strconv"
	"strings"
)

type Limit int64

const (
	LimitOff     Limit = 0
	LimitDefault Limit = 512 * mebibyte

	mebibyte = 1 << 20
)

func ParseLimit(raw string) (limit Limit, known bool) {
	name := strings.ToLower(strings.TrimSpace(raw))
	switch name {
	case "":
		return LimitDefault, true
	case "off":
		return LimitOff, true
	}
	size, err := strconv.ParseInt(name, 10, 64)
	if err != nil || size <= 0 || size > math.MaxInt64/mebibyte {
		return LimitDefault, false
	}
	return Limit(size * mebibyte), true
}
