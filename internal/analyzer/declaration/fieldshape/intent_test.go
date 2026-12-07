package fieldshape

import (
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/declaration/fieldshape/mirror"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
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
