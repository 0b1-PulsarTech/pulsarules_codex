package dartsyntax

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func TestHelperCalls(t *testing.T) {
	t.Parallel()
	contents := map[string]string{"lib/calls.dart": semanticsContents(t)["lib/calls.dart"]}
	file := summarizeInline(t, contents)["lib/calls.dart"]
	if file == nil || file.ParseError != "" {
		t.Fatalf("file = %+v", file)
	}
	byName := map[string]syntax.Call{}
	for _, call := range file.Calls {
		byName[call.Name] = call
	}
	checkExitCall(t, byName["exit"])
	checkLogCall(t, byName["info"])
	checkProbeCall(t, byName["probe"])
	checkProducedRefs(t, file.Refs)
}

func checkExitCall(t *testing.T, exit syntax.Call) {
	t.Helper()
	if exit.Package != "dart:io" || exit.Line != 5 || len(exit.Args) != 1 ||
		!exit.Args[0].HasInt || exit.Args[0].Int != 2 {
		t.Errorf("exit = %+v", exit)
	}
}

func checkLogCall(t *testing.T, logged syntax.Call) {
	t.Helper()
	if logged.Receiver != "log" || logged.Assign != "out" || len(logged.Args) != 2 {
		t.Fatalf("logged = %+v", logged)
	}
	if !slices.Equal(logged.Args[0].Idents, []string{"token", "key"}) ||
		!slices.Equal(logged.Args[1].Idents, []string{"token"}) {
		t.Errorf("idents = %+v", logged.Args)
	}
}

func checkProbeCall(t *testing.T, probe syntax.Call) {
	t.Helper()
	if len(probe.Args) != 2 || len(probe.Args[0].Inner) != 1 ||
		probe.Args[0].Inner[0].Name != "mk" || probe.Args[1].Int != -3 || !probe.Args[1].HasInt {
		t.Errorf("probe = %+v", probe)
	}
}

func checkProducedRefs(t *testing.T, refs []syntax.Ref) {
	t.Helper()
	want := []syntax.Ref{
		{Line: 7, Package: "package:grpc/grpc.dart", Name: "StatusCode.unknown", Produced: true},
		{Line: 9, Package: "package:grpc/grpc.dart", Name: "StatusCode.unknown", Produced: true},
	}
	if !slices.Equal(refs, want) {
		t.Errorf("refs = %+v, want %+v", refs, want)
	}
}
