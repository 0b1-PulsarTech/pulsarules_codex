package mixedreceiver

import "testing"

func besidePointer(method string) map[string]string {
	return map[string]string{
		"app/a.go": "package app\n\ntype Item struct{}\n\n" +
			"func (item *Item) Add() {}\n\n" +
			"func (item Item) " + method + " { panic(0) }\n",
	}
}

func TestAnalyze_PgxExceptions(t *testing.T) {
	t.Parallel()

	testCases := []struct{ name, method string }{
		{
			name:   "set dimensions inside pgtype",
			method: "SetDimensions(dims []ArrayDimension) error",
		},
		{
			name:   "set dimensions outside pgtype",
			method: "SetDimensions(dims []pgtype.ArrayDimension) error",
		},
		{name: "dimensions inside pgtype", method: "Dimensions() []ArrayDimension"},
		{name: "dimensions outside pgtype", method: "Dimensions() []pgtype.ArrayDimension"},
		{name: "an index getter", method: "Index(position int) any"},
		{name: "an index type", method: "IndexType() any"},
		{name: "a multirange length", method: "SetLen(length int) error"},
		{name: "a null check", method: "IsNull() bool"},
		{name: "range bounds with named results", method: "Bounds() (lower, upper any)"},
		{name: "bound types inside pgtype", method: "BoundTypes() (lower, upper BoundType)"},
		{
			name:   "bound types outside pgtype",
			method: "BoundTypes() (lower, upper pgtype.BoundType)",
		},
		{
			name:   "set bound types inside pgtype",
			method: "SetBoundTypes(lower, upper BoundType) error",
		},
		{
			name:   "set bound types outside pgtype",
			method: "SetBoundTypes(lower, upper pgtype.BoundType) error",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			checkSpots(t, analyzeCase{files: besidePointer(testCase.method)})
		})
	}
}

func TestAnalyze_PgxLookalikes(t *testing.T) {
	t.Parallel()

	testCases := []struct{ name, method string }{
		{name: "dimensions set from two numbers", method: "SetDimensions(width, height int) error"},
		{name: "dimensions as two numbers", method: "Dimensions() (int, int)"},
		{name: "an index by key", method: "Index(key string) int"},
		{name: "an index type by name", method: "IndexType() string"},
		{name: "a length setter without an error", method: "SetLen(length int)"},
		{name: "a null check that can fail", method: "IsNull() (bool, error)"},
		{name: "numeric bounds", method: "Bounds() (int, int)"},
		{name: "one bound type", method: "BoundTypes() BoundType"},
		{name: "bound types set from text", method: "SetBoundTypes(lower, upper string) error"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			checkSpots(t, analyzeCase{
				files: besidePointer(testCase.method),
				want:  []string{"app/a.go:7:type Item mixes pointer and value receivers"},
			})
		})
	}
}
