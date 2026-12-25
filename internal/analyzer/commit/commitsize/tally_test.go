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
	each := unit{files: files, flagged: map[string]bool{"hooked.txt": true}}
	got := readSettings(pass.ParamSet{}).measure(each)
	want := tally{
		hand:      bucket{lines: 3, files: []string{"a.go"}},
		generated: bucket{lines: 9, files: []string{"x.pb.go", "hooked.txt"}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("measure() = %+v, want %+v", got, want)
	}
}
