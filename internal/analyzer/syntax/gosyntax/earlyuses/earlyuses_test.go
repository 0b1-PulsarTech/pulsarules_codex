package earlyuses

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/failures"
)

type collectCase struct {
	name string
	body string
	want []failures.EarlyUse
}

const (
	guard  = "\n\tif err != nil {\n\t\treturn err\n\t}"
	opened = "\tuser, err := find(id)\n"
)

func found(line int, value string, kind failures.UseKind) failures.EarlyUse {
	return failures.EarlyUse{
		Line: line, Opened: 9, Value: value, Error: "err", Name: "find", Count: 2, Kind: kind,
		ErrorTested: true,
	}
}

func given(line int, value, to string) failures.EarlyUse {
	got := found(line, value, failures.UseGiven)
	got.Given = to
	return got
}

func control(body string) (string, failures.EarlyUse) {
	line := 12 + strings.Count(body, "\n")
	want := found(line+1, "user", failures.UseMember)
	want.Opened = line
	return "func g(id string) error {\n" + opened + "\tlog(user.Name)" + guard + "\n}\n", want
}

func TestCollect(t *testing.T) {
	t.Parallel()

	for _, testCase := range slices.Concat(earlyCases(), checkedCases(), passedCases()) {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			second, always := control(testCase.body)
			fset, file := parse(t, "func f(id string) error {\n"+testCase.body+"\n}\n"+second)
			got := fmt.Sprintf("%+v", Collect(fset, file))
			want := fmt.Sprintf("%+v", append(testCase.want, always))
			if got != want {
				t.Errorf("EarlyUses = %s, want %s", got, want)
			}
		})
	}
}
