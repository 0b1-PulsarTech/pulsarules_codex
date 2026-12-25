package fieldshape

import (
	"maps"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/declaration/fieldshape/mirror"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

const twinBody = "owner string; mode string; limit string; zone string"

func twin(leftPath, left, rightPath, right string) scenario {
	shapes := map[string][]syntax.Shape{
		leftPath: {typed(left, 3, twinBody+"; first string")},
	}
	if rightPath == leftPath {
		shapes[leftPath] = append(shapes[leftPath], typed(right, 9, twinBody+"; second string"))
		return scenario{shapes: shapes}
	}
	shapes[rightPath] = []syntax.Shape{typed(right, 9, twinBody+"; second string")}
	return scenario{shapes: shapes}
}

func reported(leftPath, left, rightPath, right, fields string) []string {
	return []string{
		leftPath + ":3:" + left + " repeats the fields " + fields + " of " + right +
			" (" + rightPath + ":9)",
	}
}

func ref(pkg, name string) syntax.TypeRef { return syntax.TypeRef{Package: pkg, Name: name} }

func withFlows(scene scenario, path string, flows ...syntax.TypeFlow) scenario {
	scene.flows = map[string][]syntax.TypeFlow{path: flows}
	return scene
}

func withParams(scene scenario, params pass.ParamSet) scenario {
	scene.params = params
	return scene
}

func TestAnalyze_IntentSignals(t *testing.T) {
	t.Parallel()

	const fields = "owner, mode, limit, zone"
	sameFile := twin("acme/a.go", "Booking", "acme/a.go", "Appointment")
	converted := withFlows(sameFile, "acme/a.go", syntax.TypeFlow{
		Func: "toAppointment", Inputs: []syntax.TypeRef{ref("acme", "Booking")},
		Outputs: []syntax.TypeRef{ref("acme", "Appointment")},
	})
	built := withFlows(sameFile, "acme/a.go", syntax.TypeFlow{
		Func: "plan", Inputs: []syntax.TypeRef{ref("acme", "Booking")},
		Builds: []syntax.TypeRef{ref("acme", "Appointment")},
	})
	apart := twin("acme/one/a.go", "Booking", "acme/two/b.go", "Appointment")
	ported := withFlows(apart, "acme/one/a.go", syntax.TypeFlow{
		Func: "Take", Port: true, Inputs: []syntax.TypeRef{ref("acme/one", "Booking")},
	})
	layered := twin("acme/domain/a.go", "Booking", "acme/usecases/b.go", "Appointment")
	testCases := []struct {
		name  string
		scene scenario
		want  []string
	}{
		{"converter func", converted, nil},
		{"converter builds a literal", built, nil},
		{
			"converter with the param off",
			withParams(converted, pass.ParamSet{mirror.ParamSkipConverted: false}),
			reported("acme/a.go", "Booking", "acme/a.go", "Appointment", fields),
		},
		{"port type of another package", ported, nil},
		{
			"port with the param off",
			withParams(ported, pass.ParamSet{mirror.ParamSkipPort: false}),
			reported("acme/one/a.go", "Booking", "acme/two/b.go", "Appointment", fields),
		},
		{"domain against usecases", layered, nil},
		{
			"layer with the param off",
			withParams(layered, pass.ParamSet{mirror.ParamSkipLayer: false}),
			reported("acme/domain/a.go", "Booking", "acme/usecases/b.go", "Appointment", fields),
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			assertFindings(t, testCase.scene, testCase.want)
		})
	}
}

func TestAnalyze_BookkeepingCoincidence(t *testing.T) {
	t.Parallel()

	spec := "ID string; CreatedAt string; UpdatedAt string; Active string; x string"
	other := "ID string; CreatedAt string; UpdatedAt string; Active string; y string"
	pairing := scenario{shapes: map[string][]syntax.Shape{
		"acme/a.go": {typed("Operator", 3, spec), typed("Presence", 9, other)},
	}}
	off := withParams(pairing, pass.ParamSet{mirror.ParamSkipBookkeeping: false})
	testCases := []struct {
		name  string
		scene scenario
		want  []string
	}{
		{"only bookkeeping shared", pairing, nil},
		{"param off", off, reported(
			"acme/a.go", "Operator", "acme/a.go", "Presence", "ID, CreatedAt, UpdatedAt, Active",
		)},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			assertFindings(t, testCase.scene, testCase.want)
		})
	}
}

func TestAnalyze_RoleSuffixes(t *testing.T) {
	t.Parallel()

	const fields = "owner, mode, limit, zone"
	at := func(left, right string) scenario {
		return twin("acme/a.go", left, "acme/b.go", right)
	}
	testCases := []struct {
		name  string
		scene scenario
		want  []string
	}{
		{"name plus Config", at("Enricher", "EnricherConfig"), nil},
		{"UseCase with Dependencies", at("UseCase", "Dependencies"), nil},
		{"one side has a suffix", at("Booking", "ScheduleInput"), nil},
		{
			"both sides have one",
			at("BookingInput", "ScheduleInput"),
			reported("acme/a.go", "BookingInput", "acme/b.go", "ScheduleInput", fields),
		},
		{
			"param off",
			withParams(
				at("Enricher", "EnricherConfig"),
				pass.ParamSet{mirror.ParamSkipRoleSuffix: false},
			),
			reported("acme/a.go", "Enricher", "acme/b.go", "EnricherConfig", fields),
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			assertFindings(t, testCase.scene, testCase.want)
		})
	}
}

func TestAnalyze_SameDirSubsetStaysReported(t *testing.T) {
	t.Parallel()

	advance := "ID string; CurrentNodeID string; Answers string"
	park := advance + "; ResumeAt string"
	scene := scenario{shapes: map[string][]syntax.Shape{
		"acme/run.go": {typed("AdvanceInput", 3, advance), typed("ParkInput", 9, park)},
	}}
	scene.flows = map[string][]syntax.TypeFlow{"acme/run.go": {{
		Func: "park", Inputs: []syntax.TypeRef{ref("acme", "AdvanceInput")},
		Outputs: []syntax.TypeRef{ref("acme", "ParkInput")},
	}}}
	want := "acme/run.go:3:AdvanceInput repeats the fields ID, CurrentNodeID, Answers of ParkInput" +
		" (acme/run.go:9)"
	assertFindings(t, scene, []string{want})
}

func TestAnalyze_BoundaryPairs(t *testing.T) {
	t.Parallel()

	const (
		shared = "owner string; mode string; limit int; zone string"
		names  = "owner, mode, limit, zone"
	)
	across := func(leftPath, rightPath string) scenario {
		return scenario{shapes: map[string][]syntax.Shape{
			leftPath:  {typed("Booking", 3, shared)},
			rightPath: {typed("Appointment", 9, shared+"; extra string")},
		}}
	}
	repeats := func(leftPath, rightPath string) []string {
		return reported(leftPath, "Booking", rightPath, "Appointment", names)
	}
	const (
		domain    = "acme/domain/a.go"
		entities  = "acme/domain/b.go"
		usecase   = "acme/domain/usecases/sync/a.go"
		provider  = "acme/infra/providers/x/b.go"
		repo      = "acme/infra/repositories/x/b.go"
		transport = "acme/transport/rest/b.go"
	)
	total := scenario{shapes: map[string][]syntax.Shape{
		domain: {typed("Price", 3, "amount int; currency string; scale int")},
		provider: {typed(
			"Invoice", 9, "totalAmount int; totalCurrency string; totalScale int; number string",
		)},
	}}
	mixed := across(domain, provider)
	mixed.shapes[entities] = []syntax.Shape{typed("Reservation", 15, shared)}
	grouped := scenario{shapes: map[string][]syntax.Shape{
		provider: {
			typed("Client", 3, "trackerHost string; trackerPort int; trackerKey string; x int"),
		},
	}}
	testCases := []struct {
		name  string
		scene scenario
		want  []string
	}{
		{name: "domain against infra is silent", scene: across(domain, provider)},
		{name: "domain against a repository is silent", scene: across(domain, repo)},
		{name: "domain against transport is silent", scene: across(domain, transport)},
		{name: "a usecase type is a domain type", scene: across(usecase, provider)},
		{
			name: "param off keeps the pair",
			scene: withParams(
				across(domain, provider),
				pass.ParamSet{mirror.ParamSkipBoundary: false},
			),
			want: repeats(domain, provider),
		},
		{
			name:  "domain against domain",
			scene: across(domain, entities),
			want:  repeats(domain, entities),
		},
		{name: "infra against infra", scene: across(provider, repo), want: repeats(provider, repo)},
		{
			name:  "a group repeated inside one infra struct",
			scene: grouped,
			want: []string{
				provider + ":3:trackerHost, trackerPort, trackerKey share the prefix tracker",
			},
		},
		{
			name:  "a flattened domain type keeps only the group of its own struct",
			scene: total,
			want: []string{
				provider + ":9:totalAmount, totalCurrency, totalScale share the prefix total",
			},
		},
		{
			name:  "a mixed cluster keeps the pairs of one layer",
			scene: mixed,
			want: []string{
				domain + ":3:Booking repeats the fields " + names + " of Reservation (" +
					entities + ":15)",
			},
		},
	}
	for _, dialect := range dialects() {
		for _, testCase := range testCases {
			if dialect.lang != language.Go && testCase.name != "domain against infra is silent" &&
				testCase.name != "domain against domain" {
				continue
			}
			t.Run(string(dialect.lang)+" "+testCase.name, func(t *testing.T) {
				t.Parallel()

				want := make([]string, 0, len(testCase.want))
				for _, line := range testCase.want {
					want = append(want, strings.ReplaceAll(line, ".go", dialect.ext))
				}
				params := pass.ParamSet{mirror.ParamSkipLayer: false}
				maps.Copy(params, testCase.scene.params)
				scene := withParams(testCase.scene, params)
				assertFindings(t, inLanguage(scene, dialect.lang, dialect.ext), want)
			})
		}
	}
}

const (
	folderShared = "owner string; mode string; limit int; zone string"
	folderNames  = "owner, mode, limit, zone"
)

func foldersAcross(leftDir, rightDir string) scenario {
	return scenario{
		shapes: map[string][]syntax.Shape{
			leftDir + "/a.go":  {typed("Booking", 3, folderShared)},
			rightDir + "/b.go": {typed("Appointment", 9, folderShared+"; extra string")},
		},
		params: pass.ParamSet{mirror.ParamSkipLayer: false},
	}
}

func foldersKept(leftDir, rightDir string) []string {
	return reported(leftDir+"/a.go", "Booking", rightDir+"/b.go", "Appointment", folderNames)
}

func foldersConfigured(leftDir, rightDir string, roles ...string) scenario {
	scene := foldersAcross(leftDir, rightDir)
	scene.params[mirror.ParamLayerRoles] = roles
	return scene
}

func foldersTrio(booking, reservation, appointment string) scenario {
	scene := foldersAcross(booking, appointment)
	scene.shapes[reservation+"/c.go"] = []syntax.Shape{typed("Reservation", 15, folderShared)}
	return scene
}

type folderCase struct {
	name  string
	scene scenario
	want  []string
}

func TestAnalyze_BoundaryFolders(t *testing.T) {
	t.Parallel()

	prefixed := scenario{shapes: map[string][]syntax.Shape{
		"internal/domain/client/a.go": {
			typed("Price", 3, "amount int; currency string; scale int"),
		},
		"internal/domain/order/b.go": {typed(
			"Invoice", 9, "totalAmount int; totalCurrency string; totalScale int; number string",
		)},
	}}
	pair := func(name, leftDir, rightDir string) folderCase {
		return folderCase{name, foldersAcross(leftDir, rightDir), foldersKept(leftDir, rightDir)}
	}
	silent := func(name, leftDir, rightDir string) folderCase {
		return folderCase{name: name, scene: foldersAcross(leftDir, rightDir)}
	}
	testCases := []folderCase{
		pair(
			"domain/client stays with domain/order",
			"internal/domain/client", "internal/domain/order",
		),
		pair(
			"domain/order stays with domain/store",
			"internal/domain/order", "internal/domain/store",
		),
		pair(
			"domain/contract stays with domain/order",
			"internal/domain/contract", "internal/domain/order",
		),
		pair(
			"domain/inbound/message stays with domain/order",
			"internal/domain/inbound/message", "internal/domain/order",
		),
		pair(
			"domain/usecases/order stays with domain/usecases/provider",
			"internal/domain/usecases/order", "internal/domain/usecases/provider",
		),
		pair(
			"infra/providers/uno stays with infra/workers/tick",
			"internal/infra/providers/uno", "internal/infra/workers/tick",
		),
		pair(
			"infra/postgres/models stays with infra/uno",
			"internal/infra/postgres/models", "internal/infra/uno",
		),
		pair(
			"infra/duo stays with infra/uno/service",
			"internal/infra/duo", "internal/infra/uno/service",
		),
		pair(
			"transport/rest/model stays with transport/rest/order",
			"internal/transport/rest/model", "internal/transport/rest/order",
		),
		silent(
			"domain/order crosses to infra/workers/tick",
			"internal/domain/order", "internal/infra/workers/tick",
		),
		silent(
			"domain/order crosses to infra/postgres/models",
			"internal/domain/order", "internal/infra/postgres/models",
		),
		{
			name:  "a flattened type between two domain folders stays",
			scene: prefixed,
			want: []string{
				"internal/domain/order/b.go:9:total* in Invoice repeats the fields of Price " +
					"(internal/domain/client/a.go:3)",
				"internal/domain/order/b.go:9:totalAmount, totalCurrency, totalScale " +
					"share the prefix total",
			},
		},
		{
			name: "configured layer_roles win over the folder name",
			scene: foldersConfigured(
				"internal/domain/client", "internal/domain/order", "provider=domain/client",
			),
		},
		{
			name: "a folder outside layer_roles still reads its literal name",
			scene: foldersConfigured(
				"internal/domain/client", "internal/domain/order", "provider=acme",
			),
			want: foldersKept("internal/domain/client", "internal/domain/order"),
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			assertFindings(t, testCase.scene, testCase.want)
		})
	}
}

func TestAnalyze_BoundaryClusters(t *testing.T) {
	t.Parallel()

	twoByTwo := foldersTrio("internal/domain", "internal/domain", "internal/infra")
	twoByTwo.shapes["internal/infra/d.go"] = []syntax.Shape{typed("Session", 21, folderShared)}
	testCases := []folderCase{
		{
			name:  "infra stays with transport",
			scene: foldersAcross("internal/infra", "internal/transport"),
			want:  foldersKept("internal/infra", "internal/transport"),
		},
		{
			name:  "an infra path sorting first still crosses",
			scene: foldersAcross("a/infra", "b/domain"),
		},
		{
			name:  "a cluster with infra sorting first keeps the domain pair",
			scene: foldersTrio("c/domain", "b/domain", "a/infra"),
			want: []string{
				"b/domain/c.go:15:Reservation repeats the fields " + folderNames +
					" of Booking (c/domain/a.go:3)",
			},
		},
		{
			name:  "a cluster of two per side splits by side",
			scene: twoByTwo,
			want: []string{
				"internal/domain/a.go:3:Booking repeats the fields " + folderNames +
					" of Reservation (internal/domain/c.go:15)",
				"internal/infra/b.go:9:Appointment repeats the fields " + folderNames +
					" of Session (internal/infra/d.go:21)",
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
