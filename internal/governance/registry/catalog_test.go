package registry

import (
	"slices"
	"testing"
)

func catalogIDs(listings []Listing, keep func(Listing) bool) []string {
	var ids []string
	for _, listing := range listings {
		if keep(listing) {
			ids = append(ids, listing.ID)
		}
	}
	return ids
}

func TestCatalog_RunOrder(t *testing.T) {
	t.Parallel()

	got := catalogIDs(Catalog(), func(Listing) bool { return true })
	if want := specIDs(); !slices.Equal(got, want) {
		t.Fatalf("catalog ids = %v, want %v", got, want)
	}
}

func TestCatalog_ConfigurableIDs(t *testing.T) {
	t.Parallel()

	got := catalogIDs(Catalog(), func(listing Listing) bool { return !listing.Internal })
	if want := configurableIDs(); !slices.Equal(got, want) {
		t.Fatalf("configurable catalog ids = %v, want %v", got, want)
	}
}

func TestCatalog_GroupsAndGates(t *testing.T) {
	t.Parallel()

	byID := make(map[string]entry)
	for _, spec := range specs() {
		byID[spec.ID] = spec
	}
	for _, listing := range Catalog() {
		spec := byID[listing.ID]
		if listing.Group == "" {
			t.Errorf("%s: empty group", listing.ID)
		}
		if listing.Scope != spec.gate.Scope() {
			t.Errorf("%s: scope = %q, want %q", listing.ID, listing.Scope, spec.gate.Scope())
		}
		if listing.Rule != spec.Rule || listing.Needs != spec.Needs {
			t.Errorf("%s: rule or needs differ from the table entry", listing.ID)
		}
	}
}

func TestCatalog_ParamsFollowSchema(t *testing.T) {
	t.Parallel()

	for _, listing := range Catalog() {
		spec := specByID(t, listing.ID)
		names := make([]string, len(listing.Params))
		for idx, param := range listing.Params {
			names[idx] = param.Name
		}
		if want := spec.ParamNames(); !slices.Equal(names, want) {
			t.Errorf("%s: param names = %v, want %v", listing.ID, names, want)
		}
		if spec.Schema == nil {
			continue
		}
		if !slices.Equal(listing.Params, spec.Schema.Specs()) {
			t.Errorf("%s: params differ from Schema.Specs()", listing.ID)
		}
	}
}

func specByID(t *testing.T, id string) entry {
	t.Helper()

	for _, spec := range specs() {
		if spec.ID == id {
			return spec
		}
	}
	t.Fatalf("no spec %q", id)
	return entry{}
}

func TestGate_Scope(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		gate Gate
		want string
	}{
		{name: "static", gate: GateStatic, want: "commit"},
		{name: "arch", gate: GateArch, want: "changed"},
		{name: "lint", gate: GateLint, want: "changed"},
		{name: "full only", gate: GateFullOnly, want: "full"},
		{name: "history", gate: GateHistory, want: "history"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := testCase.gate.Scope(); got != testCase.want {
				t.Fatalf("Scope() = %q, want %q", got, testCase.want)
			}
		})
	}
}
