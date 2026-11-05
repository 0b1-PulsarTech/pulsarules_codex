package dartlayout

import "strings"

const (
	sourceMarker = "lib/src/"
	testMarker   = "test/"
	sourceSuffix = ".dart"
	testSuffix   = "_test.dart"
)

func splitAt(path, marker string) (root, rest string, ok bool) {
	if rest, ok = strings.CutPrefix(path, marker); ok {
		return "", rest, true
	}
	before, after, found := strings.Cut(path, "/"+marker)
	if !found {
		return "", "", false
	}
	return before + "/", after, true
}

func TestFileOf(path string) (string, bool) {
	root, rest, ok := splitAt(path, sourceMarker)
	name, isDart := strings.CutSuffix(rest, sourceSuffix)
	if !ok || !isDart || strings.HasSuffix(path, ".g.dart") {
		return "", false
	}
	return root + testMarker + name + testSuffix, true
}

func SourceOfTestDir(dir string) (string, bool) {
	root, rest, ok := splitAt(dir+"/", testMarker)
	if !ok {
		return "", false
	}
	return root + sourceMarker + strings.TrimSuffix(rest, "/") + sourceSuffix, true
}

func IsTestFile(path string) bool { return strings.HasSuffix(path, testSuffix) }

func WithoutTestSuffix(path string) string { return strings.TrimSuffix(path, testSuffix) }
