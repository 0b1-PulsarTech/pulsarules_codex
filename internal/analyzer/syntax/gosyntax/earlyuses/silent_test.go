package earlyuses

func checkedCases() []collectCase {
	return []collectCase{
		{name: "the check comes first", body: opened + guard[1:] + "\n\tlog(user.Name)"},
		{
			name: "a conversion goes back with the error",
			body: opened + "\tname := string(user)\n\treturn name, err",
		},
		{
			name: "a length is compared with a limit",
			body: opened + "\tif len(user) < 4 {\n\t\treturn err\n\t}",
		},
		{
			name: "a deferred clean-up takes the value",
			body: opened + "\tdefer release(user)" + guard,
		},
		{
			name: "the kind of the error is asked first",
			body: opened + "\tif errors.Is(err, ErrGone) {\n\t\treturn err\n\t}\n\tlog(user.Name)",
		},
		{
			name: "a switch case checks the error",
			body: opened + "\tswitch {\n\tcase err != nil:\n\t\treturn err\n\t}\n\tlog(user.Name)",
		},
		{
			name: "the check is the condition of the binding",
			body: "\tif user, err := find(id); err == nil {\n\t\tlog(user.Name)\n\t}",
		},
		{name: "both are returned", body: opened + "\treturn user, err"},
		{name: "both are passed on", body: opened + "\trender(user, err)"},
		{
			name: "the value is compared with nil",
			body: opened + "\tif user != nil {\n\t\tlog()\n\t}" + guard,
		},
		{
			name: "the count is compared with zero",
			body: "\tpart, err := find(id)\n\tif part == 0 {\n\t\treturn err\n\t}",
		},
		{
			name: "a yes or no answer is tested",
			body: "\tfound, err := find(id)\n\tif !found {\n\t\treturn err\n\t}",
		},
		{
			name: "a length is compared with zero",
			body: "\tlines, err := find(id)\n\tif len(lines) == 0 {\n\t\treturn err\n\t}",
		},
		{
			name: "a simple test shares the condition with the error",
			body: "\tpart, err := find(id)\n\tif part > limit || err != nil {\n\t\treturn err\n\t}",
		},
	}
}

func passedCases() []collectCase {
	return []collectCase{
		{name: "a lookup in a map is no call", body: "\tuser, ok := users[id]\n\tlog(user.Name)"},
		{
			name: "a loop over a call binds no pair",
			body: "\tfor key, item := range list() {\n\t\tlog(key, item)\n\t}",
		},
		{
			name: "a span ended before the context is used",
			body: "\tctx, span := tracer.Start(ctx)\n\tdefer span.End()\n\tlog(ctx)",
		},
		{name: "the error is thrown away", body: "\tuser, _ := find(id)\n\tlog(user.Name)"},
		{
			name: "a deferred literal holds the error",
			body: opened + "\tdefer func() { log(err) }()\n\tlog(user.Name)",
		},
		{
			name: "a literal declared first holds the error",
			body: "\tvar err error\n\tdefer func() { log(err) }()\n\tuser, err := find(id)\n" +
				"\tlog(user.Name)",
		},
		{
			name: "the value is written again first",
			body: opened + "\tuser = other\n\tlog(user.Name)",
		},
		{name: "the value is thrown away", body: opened + "\t_ = user" + guard},
	}
}
