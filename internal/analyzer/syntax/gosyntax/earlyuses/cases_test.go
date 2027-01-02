package earlyuses

import "github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/failures"

func earlyCases() []collectCase {
	renamed := given(10, "user", "save")
	renamed.Error = "problem"
	unchecked := given(10, "user", "log")
	unchecked.ErrorTested = false
	method := found(10, "user", failures.UseMember)
	method.Name, method.Receiver = "Find", "repo"
	unnamed := found(10, "user", failures.UseGiven)
	unnamed.Name, unnamed.Via, unnamed.Given = "Find", "Find", "log"
	shadowed := given(14, "user", "log")
	shadowed.ErrorTested = true
	second := given(10, "user", "log")
	second.Position, second.Count = 1, 3
	return []collectCase{
		{
			name: "a field read before the check",
			body: opened + "\tlog(user.Name)" + guard,
			want: []failures.EarlyUse{found(10, "user", failures.UseMember)},
		},
		{
			name: "a sum before the check",
			body: "\tpart, err := find(id)\n\ttotal += part" + guard,
			want: []failures.EarlyUse{found(10, "part", failures.UseStored)},
		},
		{
			name: "an error with another name",
			body: "\tuser, problem := find(id)\n\tsave(user)\n\tif problem != nil {\n" +
				"\t\treturn problem\n\t}",
			want: []failures.EarlyUse{renamed},
		},
		{
			name: "a pointer followed before the check",
			body: opened + "\tcopied := *user" + guard,
			want: []failures.EarlyUse{found(10, "user", failures.UseDeref)},
		},
		{
			name: "a value passed on before the error is returned",
			body: "\traw, err := find(id)\n\tlines := trim(raw)\n\treturn lines, err",
			want: []failures.EarlyUse{given(10, "raw", "trim")},
		},
		{
			name: "a field read in the condition ahead of the error",
			body: opened + "\tif user.Name == \"\" || err != nil {\n\t\treturn err\n\t}",
			want: []failures.EarlyUse{found(10, "user", failures.UseMember)},
		},
		{
			name: "an error overwritten before it is read",
			body: opened + "\tlog(user)\n\t_, err = find(id)",
			want: []failures.EarlyUse{unchecked},
		},
		{
			name: "a method called on the value",
			body: "\tuser, err := repo.Find(id)\n\tuser.Touch()" + guard,
			want: []failures.EarlyUse{method},
		},
		{
			name: "an inner error is another name",
			body: opened + "\tif ok {\n\t\terr := ping()\n\t\tlog(err)\n\t}\n\tlog(user)\n" +
				"\treturn err",
			want: []failures.EarlyUse{shadowed},
		},
		{
			name: "the second of two values",
			body: "\t_, user, err := find(id)\n\tlog(user)" + guard,
			want: []failures.EarlyUse{second},
		},
		{
			name: "a value read through a second name",
			body: opened + "\tcopied := user\n\tlog(copied.Name)" + guard,
			want: []failures.EarlyUse{found(11, "copied", failures.UseMember)},
		},
		{
			name: "a pair inside a function literal",
			body: "\trun(func() error {\n\t\tuser, err := find(id)\n\t\tlog(user.Name)\n" +
				"\t\treturn err\n\t})",
			want: []failures.EarlyUse{{
				Line: 11, Opened: 10, Value: "user", Error: "err", Name: "find", Count: 2,
				Kind: failures.UseMember, ErrorTested: true,
			}},
		},
		{
			name: "a method on a receiver with no written path",
			body: "\tuser, err := caches[0].Find(id)\n\tlog(user)" + guard,
			want: []failures.EarlyUse{unnamed},
		},
	}
}
