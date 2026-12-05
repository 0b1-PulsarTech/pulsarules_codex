package duration

import (
	"go/ast"
	"go/token"
)

func GoUnit(name string) float64 {
	switch name {
	case "Nanosecond":
		return MsPerNano
	case "Microsecond":
		return MsPerMicro
	case "Millisecond":
		return 1
	case "Second":
		return MsPerSecond
	case "Minute":
		return MsPerMinute
	case "Hour":
		return MsPerHour
	}
	return 0
}

type product struct {
	count   float64
	unit    float64
	units   int
	unknown int
}

func (prod *product) add(expr ast.Expr) {
	switch typed := ast.Unparen(expr).(type) {
	case *ast.BinaryExpr:
		if typed.Op != token.MUL {
			prod.unknown++
			return
		}
		prod.add(typed.X)
		prod.add(typed.Y)
	case *ast.BasicLit:
		value, ok := ParseNumber(typed.Value)
		if !ok || (typed.Kind != token.INT && typed.Kind != token.FLOAT) {
			prod.unknown++
			return
		}
		prod.count *= value
	case *ast.SelectorExpr:
		factor := GoUnit(typed.Sel.Name)
		if factor == 0 {
			prod.unknown++
			return
		}
		prod.unit = factor
		prod.units++
	default:
		prod.unknown++
	}
}

func Go(expr ast.Expr) Measure {
	prod := product{count: 1}
	prod.add(expr)
	if prod.units != 1 {
		return Measure{}
	}
	if prod.unknown > 0 {
		return Measure{Unit: prod.unit}
	}
	return Measure{Millis: prod.count * prod.unit, Unit: prod.unit, HasMillis: true}
}
