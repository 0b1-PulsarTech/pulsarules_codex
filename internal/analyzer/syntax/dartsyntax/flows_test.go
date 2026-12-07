package dartsyntax

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func renderFlows(flows []syntax.TypeFlow) []string {
	out := make([]string, 0, len(flows))
	for _, flow := range flows {
		port := ""
		if flow.Port {
			port = " port"
		}
		out = append(out, fmt.Sprintf("%s%s in=%s out=%s build=%s", flow.Func, port,
			renderRefs(flow.Inputs), renderRefs(flow.Outputs), renderRefs(flow.Builds)))
	}
	return out
}

func TestSummarizeTypeFlows(t *testing.T) {
	t.Parallel()
	const (
		local = "lib/flows.dart"
		row   = "package:acme_core/row.dart"
		money = "package:acme_core/money.dart"
		tag   = "package:acme_core/ids.dart"
	)
	testCases := []struct {
		name string
		src  string
		want []string
	}{
		{
			name: "constructors methods ports and builds",
			src:  fixture(t, "flow_mixed.dart.txt"),
			want: []string{
				"Receipt.draft in=[" + money + "#Money] out=[" + local + "#Receipt] build=[]",
				"Order.fromRow in=[" + row + "#Row] out=[" + local + "#Order] build=[" +
					local + "#Order]",
				"Order.empty in=[] out=[" + local + "#Order] build=[]",
				"Order.toReceipt in=[" + local + "#Order " + tag + "#Tag] out=[" + local +
					"#Receipt] build=[" + local + "#Audit " + local + "#Receipt " + money + "#Money]",
				"Order.make in=[] out=[" + local + "#Order] build=[" + tag + "#Order]",
				"Gateway.fetch port in=[" + tag + "#Tag] out=[" + local + "#Order] build=[]",
				"Gateway.close in=[" + local + "#Gateway] out=[] build=[]",
				"Reader.rows port in=[] out=[" + row + "#Row] build=[]",
				"build in=[" + local + "#Order] out=[" + local + "#Receipt] build=[" +
					local + "#Receipt " + money + "#Money]",
			},
		},
		{
			name: "redirecting factory builds its target",
			src:  "class A { factory A.b() = C; }\nclass C extends A {}\n",
			want: []string{"A.b in=[] out=[" + local + "#A] build=[" + local + "#C]"},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			file := summarizeInline(t, map[string]string{local: testCase.src})[local]
			if got := renderFlows(file.TypeFlows); !slices.Equal(got, testCase.want) {
				t.Errorf("flows\n%s\nwant\n%s",
					strings.Join(got, "\n"), strings.Join(testCase.want, "\n"))
			}
		})
	}
}

func TestSummarizeTypeFlowLines(t *testing.T) {
	t.Parallel()
	const path = "lib/line.dart"
	file := summarizeInline(t, map[string]string{
		path: "class Row {}\nclass A {\n  A.from(Row row);\n}\n",
	})[path]
	if len(file.TypeFlows) != 1 || file.TypeFlows[0].Line != 3 {
		t.Errorf("flows = %+v, want one flow at line 3", file.TypeFlows)
	}
}
