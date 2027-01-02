package earlyuses

import (
	"fmt"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/failures"
)

func TestCollect_UseKinds(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		decl string
		body string
		kind failures.UseKind
	}{
		{name: "an element read", body: "\tlog(user[0])", kind: failures.UseIndex},
		{name: "a slice taken", body: "\tlog(user[:1])", kind: failures.UseIndex},
		{name: "a value called", body: "\tuser()", kind: failures.UseDeref},
		{name: "a field of a literal", body: "\tlog(T{User: user})", kind: failures.UseStored},
		{name: "a value sent", body: "\tqueue <- user", kind: failures.UseStored},
		{name: "a field that keeps it", body: "\tcache.user = user", kind: failures.UseStored},
		{name: "a package name that keeps it", body: "\tlast = user", kind: failures.UseStored},
		{
			name: "a package variable of this file keeps it", decl: "var last User\n\n",
			body: "\tlast = user", kind: failures.UseStored,
		},
		{name: "a compound target", body: "\tuser += 1", kind: failures.UseOther},
		{name: "a value returned alone", body: "\tlog(); return user", kind: failures.UseOther},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			fset, file := parse(
				t,
				testCase.decl+"func f(id string) error {\n"+opened+testCase.body+guard+"\n}\n",
			)
			var got []failures.UseKind
			for _, use := range Collect(fset, file) {
				got = append(got, use.Kind)
			}
			if want := []failures.UseKind{testCase.kind}; fmt.Sprint(got) != fmt.Sprint(want) {
				t.Errorf("kinds = %v, want %v", got, want)
			}
		})
	}
}
