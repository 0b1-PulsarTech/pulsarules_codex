package dartsyntax

import (
	"fmt"
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func TestCollectDartInterpolated(t *testing.T) {
	t.Parallel()

	const source = `void run(String name) {
  probe('order sent');
  probe('order $name sent');
  probe('order ' + name);
  probe('order ' 'sent');
  probe(name);
  probe(2 + 1);
}
`
	file := summarizeInline(t, map[string]string{"lib/a.dart": source})["lib/a.dart"]
	if file == nil || file.ParseError != "" {
		t.Fatalf("file = %+v", file)
	}
	var lines []int
	for _, call := range file.Calls {
		if call.Args[0].Interpolated {
			lines = append(lines, call.Line)
		}
	}
	if want := []int{3, 4}; !slices.Equal(lines, want) {
		t.Fatalf("interpolated lines = %v, want %v", lines, want)
	}
}

func TestCollectDartSettings(t *testing.T) {
	t.Parallel()

	const source = `void run() {
  client.badCertificateCallback = (cert, host, port) => true;
  final other = HttpClient()..badCertificateCallback = (cert, host, port) { return true; };
  connect(host, onBadCertificate: allowBadCertificates, retries: 3);
  verify = false;
  client.strict = isStrict();
  client.badCertificateCallback = (cert, host, port) => pins.contains(cert.sha1);
}
`
	want := []syntax.Setting{
		{Line: 2, Key: "badCertificateCallback", Value: "() true"},
		{Line: 3, Key: "badCertificateCallback", Value: "() true"},
		{Line: 4, Key: "onBadCertificate", Value: "allowBadCertificates"},
		{Line: 4, Key: "retries", Value: "3"},
	}
	file := summarizeInline(t, map[string]string{"lib/a.dart": source})["lib/a.dart"]
	if file == nil || !slices.Equal(file.Settings, want) {
		t.Fatalf("file = %+v, want settings %+v", file, want)
	}
}

func TestCollectDartNilGuards(t *testing.T) {
	t.Parallel()

	const source = `void run() {
  _monitor?.failed();
  if (_monitor != null) _monitor.done();
  if (ready && this.monitor != null) {
    this.monitor!.done();
  }
  if (monitor != null) this.monitor = monitor;
  monitor ??= const Discard();
  if (error != null) _monitor.failed();
  _monitor.done();
}
void leave() {
  if (monitor == null) return;
  if (null == tracer || off) {
    return;
  }
  if (metrics == null) skip(); else metrics.hit();
  probe != null ? probe.done() : null;
  tracer.start();
  monitor.done();
}
bool check() {
  if (monitor == null) return false;
  return monitor.done();
}
`
	want := []syntax.NilGuard{
		{Line: 2, Operand: "_monitor", Method: "failed"},
		{Line: 3, Operand: "_monitor", Method: "done"},
		{Line: 4, Operand: "this.monitor", Method: "done"},
		{Line: 13, Operand: "monitor", Method: "done"},
		{Line: 14, Operand: "tracer", Method: "start"},
		{Line: 17, Operand: "metrics", Method: "hit"},
		{Line: 18, Operand: "probe", Method: "done"},
	}
	file := summarizeInline(t, map[string]string{"lib/a.dart": source})["lib/a.dart"]
	if file == nil || !slices.Equal(file.NilGuards, want) {
		t.Fatalf("file = %+v, want guards %+v", file, want)
	}
}

func TestCollectDartSwallows(t *testing.T) {
	t.Parallel()

	const source = `int? run() {
  try { go(); } catch (_) {}
  try { go(); } on Exception catch (_) {
    return null;
  }
  try { go(); } on FormatException {
    // Why it is fine.
  }
  go().catchError((_) {});
  go().catchError((_) => null);
  try { go(); } catch (error) { report(error); }
  try { go(); } catch (error) { return fallback(); }
  try { go(); } catch (_) { rethrow; }
  go().catchError(report);
}
`
	want := []syntax.Swallow{
		{Line: 2, EndLine: 2, Kind: syntax.SwallowEmpty},
		{Line: 3, EndLine: 5, Types: []string{"Exception"}, Kind: syntax.SwallowDefault},
		{Line: 6, EndLine: 8, Types: []string{"FormatException"}, Kind: syntax.SwallowEmpty},
		{Line: 9, EndLine: 9, Kind: syntax.SwallowEmpty},
		{Line: 10, EndLine: 10, Kind: syntax.SwallowDefault},
	}
	same := func(left, right syntax.Swallow) bool {
		return fmt.Sprint(left) == fmt.Sprint(right)
	}
	file := summarizeInline(t, map[string]string{"lib/a.dart": source})["lib/a.dart"]
	if file == nil || !slices.EqualFunc(file.Swallows, want, same) {
		t.Fatalf("file = %+v, want swallows %+v", file, want)
	}
}
