package layerrole

import "testing"

func TestOf(t *testing.T) {
	t.Parallel()
	type roleCase struct {
		name string
		path string
		want Role
	}
	testCases := []roleCase{
		{"domain go", "internal/domain/user/user.go", RoleDomain},
		{"domain dart", "lib/src/domain/user.dart", RoleDomain},
		{"domain ts", "src/lib/domain/user.ts", RoleDomain},
		{"domain py", "src/acme/domain/user.py", RoleDomain},
		{"usecase go", "internal/usecase/create.go", RoleUsecase},
		{"usecase dart", "lib/src/usecases/create.dart", RoleUsecase},
		{"usecase ts", "src/lib/server/services/create.ts", RoleUsecase},
		{"usecase py", "src/acme/application/create.py", RoleUsecase},
		{"transport go", "internal/transport/http/user.go", RoleTransport},
		{"transport dart", "lib/src/controllers/user.dart", RoleTransport},
		{"transport ts", "src/lib/server/routes/user.ts", RoleTransport},
		{"transport py", "src/acme/handlers/user.py", RoleTransport},
		{"persistence go", "internal/infra/repository/user.go", RolePersistence},
		{"persistence dart", "lib/src/storage/user.dart", RolePersistence},
		{"persistence ts", "src/lib/server/db/user.ts", RolePersistence},
		{"persistence py", "src/acme/persistence/user.py", RolePersistence},
		{"provider go", "internal/provider/mail/send.go", RoleProvider},
		{"provider dart", "lib/src/gateways/mail.dart", RoleProvider},
		{"provider ts", "src/lib/server/clients/mail.ts", RoleProvider},
		{"provider py", "src/acme/adapters/mail.py", RoleProvider},
		{"config go", "cmd/acme/main.go", RoleConfig},
		{"config dart", "lib/src/bootstrap/app.dart", RoleConfig},
		{"config ts", "src/lib/server/config/env.ts", RoleConfig},
		{"config py", "src/acme/setup/app.py", RoleConfig},
		{"deepest wins", "cmd/x/internal/domain/entities/user.go", RoleDomain},
		{"suffix repo", "internal/userrepo/user.go", RolePersistence},
		{"suffix api", "internal/billingapi/user.go", RoleTransport},
		{"suffix http", "internal/userhttp/user.go", RoleTransport},
		{"suffix store", "internal/sessionstore/user.go", RolePersistence},
		{"pair domain ent", "internal/domain/payment/charge.go", RoleDomain},
		{"pair needs parent", "internal/billing/payment/charge.go", RoleUnknown},
		{"file name ignored", "internal/misc/repo.go", RoleUnknown},
		{"unknown", "internal/misc/util_thing.go", RoleUnknown},
		{"bare file", "main.go", RoleUnknown},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			if got := Of(testCase.path, Default()); got != testCase.want {
				t.Fatalf("Of(%q) = %q, want %q", testCase.path, got, testCase.want)
			}
		})
	}
}

func TestOverride(t *testing.T) {
	t.Parallel()
	type overrideCase struct {
		name         string
		entries      []string
		path         string
		want         Role
		wantProblems int
	}
	testCases := []overrideCase{
		{"replaces role", []string{"domain=kernel"}, "internal/kernel/x.go", RoleDomain, 0},
		{
			"replaced default gone",
			[]string{"domain=kernel"},
			"internal/domain/x.go",
			RoleUnknown,
			0,
		},
		{"other roles kept", []string{"domain=kernel"}, "internal/http/x.go", RoleTransport, 0},
		{"two segments", []string{"usecase=flows, jobs"}, "src/jobs/x.py", RoleUsecase, 0},
		{"no equals", []string{"domain"}, "internal/domain/x.go", RoleDomain, 1},
		{"unknown role", []string{"weird=kernel"}, "internal/kernel/x.go", RoleUnknown, 1},
		{"empty segments", []string{"domain="}, "internal/domain/x.go", RoleDomain, 1},
		{"bad entry skipped", []string{"nope", "config=boot"}, "boot/x.go", RoleConfig, 1},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			table, problems := Override(Default(), testCase.entries)
			if len(problems) != testCase.wantProblems {
				t.Fatalf("problems = %v, want %d", problems, testCase.wantProblems)
			}
			if got := Of(testCase.path, table); got != testCase.want {
				t.Fatalf("Of(%q) = %q, want %q", testCase.path, got, testCase.want)
			}
		})
	}
}

func TestFind_Order(t *testing.T) {
	t.Parallel()
	table := Table{
		{Role: "outer", Rank: 1, Patterns: []string{"cmd"}},
		{Role: "inner", Rank: 2, Patterns: []string{"domain"}},
	}
	segments := []string{"cmd", "x", "domain"}
	type orderCase struct {
		order    Order
		wantRole Role
		wantRank int
	}
	testCases := []orderCase{
		{OrderShallowest, "outer", 1},
		{OrderDeepest, "inner", 2},
	}
	for _, testCase := range testCases {
		t.Run(string(testCase.order), func(t *testing.T) {
			t.Parallel()
			rule, found := Find(segments, table, testCase.order)
			if !found || rule.Role != testCase.wantRole || rule.Rank != testCase.wantRank {
				t.Fatalf("Find = %v %v, want %q rank %d",
					rule, found, testCase.wantRole, testCase.wantRank)
			}
		})
	}
}
