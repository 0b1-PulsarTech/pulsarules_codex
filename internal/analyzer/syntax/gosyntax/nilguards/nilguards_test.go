package nilguards

import (
	"go/parser"
	"go/token"
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func TestCollect(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		text string
		want []syntax.NilGuard
	}{
		{
			name: "a call guarded by the presence of its receiver",
			text: "func (service *Service) f() {\n" +
				"\tif service.monitor != nil {\n" +
				"\t\tservice.monitor.Failed()\n" +
				"\t}\n" +
				"\tif ok && nil != monitor {\n" +
				"\t\tlog()\n" +
				"\t\tmonitor.Done()\n" +
				"\t}\n" +
				"}\n",
			want: []syntax.NilGuard{
				{Line: 3, Operand: "service.monitor", Method: "Failed"},
				{Line: 6, Operand: "monitor", Method: "Done"},
			},
		},
		{
			name: "a call after an early return or in the other branch",
			text: "func (service *Service) f() {\n" +
				"\tif service.monitor == nil || off {\n" +
				"\t\treturn\n" +
				"\t}\n" +
				"\tfor range items {\n" +
				"\t\tif nil == monitor {\n" +
				"\t\t\tcontinue\n" +
				"\t\t}\n" +
				"\t\tmonitor.Done()\n" +
				"\t}\n" +
				"\tif tracer == nil {\n" +
				"\t\tlog()\n" +
				"\t} else {\n" +
				"\t\ttracer.Start()\n" +
				"\t}\n" +
				"\tservice.monitor.Failed()\n" +
				"}\n",
			want: []syntax.NilGuard{
				{Line: 3, Operand: "service.monitor", Method: "Failed"},
				{Line: 7, Operand: "monitor", Method: "Done"},
				{Line: 12, Operand: "tracer", Method: "Start"},
			},
		},
		{
			name: "a required value, a nil-safe method and no call after the return",
			text: "func New(monitor Monitor) (*Service, error) {\n" +
				"\tif monitor == nil {\n" +
				"\t\treturn nil, errMissing\n" +
				"\t}\n" +
				"\tmonitor.Start()\n" +
				"\treturn &Service{monitor}, nil\n" +
				"}\n" +
				"func (monitor *Monitor) Done() {\n" +
				"\tif monitor == nil {\n" +
				"\t\treturn\n" +
				"\t}\n" +
				"\tmonitor.count()\n" +
				"}\n" +
				"func set(monitor Monitor) {\n" +
				"\tif monitor == nil {\n" +
				"\t\treturn\n" +
				"\t}\n" +
				"\tclient.monitor = monitor\n" +
				"}\n",
		},
		{
			name: "an assignment, a nil default and another receiver",
			text: "func f() {\n" +
				"\tif monitor != nil {\n" +
				"\t\tclient.monitor = monitor\n" +
				"\t}\n" +
				"\tif monitor == nil {\n" +
				"\t\tmonitor = Discard{}\n" +
				"\t}\n" +
				"\tif err != nil {\n" +
				"\t\tmonitor.Failed()\n" +
				"\t}\n" +
				"}\n",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			fset := token.NewFileSet()
			file, err := parser.ParseFile(fset, "a.go", "package a\n"+testCase.text, 0)
			if err != nil {
				t.Fatalf("parse: %v", err)
			}
			got := Collect(fset, file)
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("nilguards = %+v, want %+v", got, testCase.want)
			}
		})
	}
}
