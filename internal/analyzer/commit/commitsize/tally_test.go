package commitsize

import (
	"reflect"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs"
)

func TestSettingsMeasure(t *testing.T) {
	t.Parallel()

	files := []vcs.NumstatEntry{
		edit("a.go", 3), edit("go.sum", 90), edit("x.pb.go", 7), edit("hooked.txt", 2),
	}
	got := readSettings(pass.ParamSet{}).measure(files, map[string]bool{"hooked.txt": true})
	want := tally{
		handLines: 3, generatedLines: 9,
		handFiles: []string{"a.go"}, generatedFiles: []string{"x.pb.go", "hooked.txt"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("measure() = %+v, want %+v", got, want)
	}
}
