package fieldshape

import (
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func priced(name string, line int, lead, prefix string) syntax.Shape {
	list := make([]syntax.ShapeField, 0, 4)
	list = append(list, field(lead, "string"))
	for _, suffix := range []string{"Min", "Max", "Step"} {
		list = append(list, field(prefix+suffix, "int64"))
	}
	return shapeAt(name, line, list)
}

func twoFiles(first, second syntax.Shape) scenario {
	return scenario{shapes: map[string][]syntax.Shape{
		"acme/product.go": {first}, "acme/input.go": {second},
	}}
}

func TestAnalyze_RuleCGroups(t *testing.T) {
	t.Parallel()

	withRef := priced("Product", 7, "ID", "Price")
	withRef.Fields = append(withRef.Fields, field("Input", "*ProductInput"))
	mistyped := priced("ProductInput", 20, "Name", "Price")
	mistyped.Fields[3].Type = "float64"
	groupA := "acme/product.go:7:PriceMin, PriceMax, PriceStep share the prefix Price"
	groupB := "acme/input.go:20:PriceMin, PriceMax, PriceStep share the prefix Price"
	both := twoFiles(
		priced("Product", 7, "ID", "Price"),
		priced("ProductInput", 20, "Name", "Price"),
	)
	testCases := []struct {
		name  string
		scene scenario
		want  []string
	}{
		{
			"group repeated in another struct",
			both,
			[]string{
				groupA,
				groupB,
				"acme/input.go:20:Price{Min, Max, Step} in ProductInput repeats Product.Price (acme/product.go:7)",
			},
		},
		{
			"a reference between the shapes skips the pair",
			twoFiles(withRef, priced("ProductInput", 20, "Name", "Price")),
			[]string{groupA, groupB},
		},
		{
			"suffixes must match by type", twoFiles(priced("Product", 7, "ID", "Price"), mistyped),
			[]string{groupA, groupB},
		},
		{
			"prefix words may differ",
			twoFiles(
				priced("Product", 7, "ID", "Price"), priced("Quote", 4, "ID", "Cost"),
			),
			[]string{
				groupA,
				"acme/input.go:4:CostMin, CostMax, CostStep share the prefix Cost",
				"acme/input.go:4:Cost{Min, Max, Step} in Quote repeats Product.Price (acme/product.go:7)",
			},
		},
		{
			"min_repeated raised",
			scenario{shapes: both.shapes, params: pass.ParamSet{paramMinRepeated: 4}},
			[]string{groupA, groupB},
		},
		{
			"only the changed side reports",
			scenario{shapes: both.shapes, changed: []string{"acme/product.go"}},
			[]string{
				groupA,
				"acme/product.go:7:Price{Min, Max, Step} in Product repeats ProductInput.Price (acme/input.go:20)",
			},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			assertFindings(t, testCase.scene, testCase.want)
		})
	}
}

func TestAnalyze_RuleCExistingShape(t *testing.T) {
	t.Parallel()

	budget := shapeAt("Budget", 91, fields(
		"ID", "ApprovalRequestedBy", "ApprovalAt", "ApprovalReason",
	))
	approval := shapeAt("Approval", 130, fields("RequestedBy", "At", "Reason", "Note"))
	wide := shapeAt("Approval", 130, fields(
		"RequestedBy", "At", "Reason", "A", "B", "C", "D", "E",
	))
	groupFinding := "acme/product.go:91:ApprovalRequestedBy, ApprovalAt, ApprovalReason " +
		"share the prefix Approval"
	repeats := "acme/product.go:91:Approval* in Budget repeats the fields of Approval (acme/input.go:130)"
	testCases := []struct {
		name  string
		scene scenario
		want  []string
	}{
		{
			"group matches an existing shape",
			twoFiles(budget, approval),
			[]string{groupFinding, repeats},
		},
		{"coverage below half", twoFiles(budget, wide), []string{groupFinding}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			assertFindings(t, testCase.scene, testCase.want)
		})
	}
}

func TestAnalyze_RuleCWholeStruct(t *testing.T) {
	t.Parallel()

	row := shapeAt("Row", 3, fields("ID", "Email", "Phone", "City", "Zip"))
	domain := shapeAt("Contact", 9, fields("ID", "Email", "Phone", "City", "Age"))
	small := shapeAt("Tiny", 9, fields("ID", "Email", "Phone", "A", "B", "C", "D", "E"))
	scene := twoFiles(row, domain)
	off := pass.ParamSet{paramWholeStructs: false}
	repeats := "acme/input.go:9:Contact repeats the fields ID, Email, Phone, City of Row (acme/product.go:3)"
	testCases := []struct {
		name  string
		scene scenario
		want  []string
	}{
		{"on by default", scene, []string{repeats}},
		{"turned off", scenario{shapes: scene.shapes, params: off}, nil},
		{"coverage below half", twoFiles(row, small), nil},
		{
			"own struct fields never pair", one("acme/product.go", shapeAt("Solo", 3,
				fields("ID", "Email", "Phone", "City"))), nil,
		},
		{
			"min_repeated raised", scenario{
				shapes: scene.shapes, params: pass.ParamSet{paramMinRepeated: 5},
			}, nil,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			assertFindings(t, testCase.scene, testCase.want)
		})
	}
}

func TestAnalyze_RuleCModules(t *testing.T) {
	t.Parallel()

	both := twoFiles(
		priced("Product", 7, "ID", "Price"),
		priced("ProductInput", 20, "Name", "Price"),
	)
	apart := scenario{shapes: both.shapes, files: map[string]string{
		"acme/go.mod": "module acme.example/one\n",
	}}
	together := scenario{shapes: map[string][]syntax.Shape{
		"one/a.go": {priced("Product", 7, "ID", "Price")},
		"two/b.go": {priced("ProductInput", 20, "Name", "Price")},
	}, files: map[string]string{"one/go.mod": "module one\n", "two/go.mod": "module two\n"}}
	testCases := []struct {
		name  string
		scene scenario
		want  []string
	}{
		{
			"one module",
			apart,
			[]string{
				"acme/input.go:20:Price{Min, Max, Step} in ProductInput repeats Product.Price (acme/product.go:7)",
				"acme/input.go:20:PriceMin, PriceMax, PriceStep share the prefix Price",
				"acme/product.go:7:PriceMin, PriceMax, PriceStep share the prefix Price",
			},
		},
		{"separate modules", together, []string{
			"one/a.go:7:PriceMin, PriceMax, PriceStep share the prefix Price",
			"two/b.go:20:PriceMin, PriceMax, PriceStep share the prefix Price",
		}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			assertFindings(t, testCase.scene, testCase.want)
		})
	}
}
