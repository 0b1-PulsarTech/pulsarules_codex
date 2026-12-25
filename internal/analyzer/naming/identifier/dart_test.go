package identifier

import (
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/dartfixture"
)

func TestAnalyzeDart(t *testing.T) {
	t.Parallel()
	const source = `int retry1 = 0;
int retry2 = 0;
int sha256 = 0;
String strName = '';
int userId = 0;
final HttpClient httpClient = HttpClient();
int fetch(int data) {
  final info = 1;
  final temp = data + info;
  return temp;
}
class Scale {
  static const Step s1 = Step('s1', 1);
  static const Step s2 = Step('s2', 2);
  final Color mountain1;
  final Color mountain2;
  const Scale(this.mountain1, this.mountain2);
  int tally(int iCount) => iCount;
}
const int strLimit = 3;
enum Tier { tier1, tier2 }
int total(List<int> items) {
  int inner(int strInner) => strInner;
  return items.map((int strItem) => strItem).length + inner(1);
}
`
	ctx := dartfixture.Context(t, map[string]string{"lib/src/a.dart": source})
	got := NewAnalyzer().Analyze(ctx)
	lines := make([]string, 0, len(got))
	for _, hit := range got {
		lines = append(lines, hit.Message)
	}
	want := []string{
		`numbered name "retry1" suggests sequential naming`,
		`numbered name "retry2" suggests sequential naming`,
		`name "strName" appears to use Hungarian notation`,
		`name "data" contains a noise word`,
		`name "info" contains a noise word`,
		`name "temp" contains a noise word`,
		`numbered name "s1" suggests sequential naming`,
		`numbered name "s2" suggests sequential naming`,
		`name "iCount" appears to use Hungarian notation`,
		`name "strLimit" appears to use Hungarian notation`,
		`numbered name "tier1" suggests sequential naming`,
		`numbered name "tier2" suggests sequential naming`,
		`name "userId" spells an acronym as a word, write "userID"`,
	}
	if strings.Join(lines, "\n") != strings.Join(want, "\n") {
		t.Fatalf("messages = %q, want %q", lines, want)
	}
}
