package summarycache

import (
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func TestSubject_Key(t *testing.T) {
	t.Parallel()

	subject := func(path, content, inputs string) Subject {
		source := syntax.Source{Path: path, Content: []byte(content)}
		return Subject{Source: source, Inputs: inputs}
	}
	base := subject("lib/a.dart", "x", "app")
	asTest := base
	asTest.IsTest = true
	testCases := []struct {
		name     string
		subject  Subject
		version  string
		wantSame bool
	}{
		{"same subject and version", base, "v1", true},
		{"other version", base, "v2", false},
		{"other content", subject("lib/a.dart", "y", "app"), "v1", false},
		{"other path", subject("lib/b.dart", "x", "app"), "v1", false},
		{"other language", subject("lib/a.py", "x", "app"), "v1", false},
		{"other parse inputs", subject("lib/a.dart", "x", "web"), "v1", false},
		{"judged as a test", asTest, "v1", false},
		{"a byte moved between inputs and content", subject("lib/a.dart", "px", "ap"), "v1", false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			isSame := testCase.subject.key(testCase.version) == base.key("v1")
			if isSame != testCase.wantSame {
				t.Fatalf("same key = %v, want %v", isSame, testCase.wantSame)
			}
		})
	}
}
