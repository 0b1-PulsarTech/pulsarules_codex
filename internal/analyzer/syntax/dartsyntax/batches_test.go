package dartsyntax

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func sizedRequests(mebibytes ...int) []request {
	requests := make([]request, len(mebibytes))
	for idx, size := range mebibytes {
		requests[idx] = request{
			Path: fmt.Sprintf("%d.dart", idx), Content: strings.Repeat("a", size<<20),
		}
	}
	return requests
}

type batchRecorder struct {
	sizes []int
	fails map[int]error
}

func (recorder *batchRecorder) run(
	_ context.Context, part []request,
) (map[string]*syntax.File, error) {
	call := len(recorder.sizes)
	recorder.sizes = append(recorder.sizes, len(part))
	if err := recorder.fails[call]; err != nil {
		return nil, err
	}
	files := map[string]*syntax.File{}
	for _, item := range part {
		files[item.Path] = &syntax.File{}
	}
	return files, nil
}

func TestSummarizeBatches(t *testing.T) {
	t.Parallel()

	errMiddle := errors.New("killed in the middle")
	errLast := errors.New("killed at the end")
	slow := fmt.Errorf("dart helper run: %w", context.DeadlineExceeded)
	stopped := fmt.Errorf("dart helper run: %w", context.Canceled)

	testCases := []struct {
		name      string
		sizes     []int
		fails     map[int]error
		wantSizes []int
		wantFiles []string
		wantErr   error
	}{
		{name: "nothing to read runs nothing"},
		{
			name: "batches are cut by bytes", sizes: []int{5, 5, 5},
			wantSizes: []int{2, 1}, wantFiles: []string{"0.dart", "1.dart", "2.dart"},
		},
		{
			name: "a file over the cut goes alone", sizes: []int{1, 13, 1},
			wantSizes: []int{1, 1, 1}, wantFiles: []string{"0.dart", "1.dart", "2.dart"},
		},
		{
			name: "a failed batch keeps the others", sizes: []int{12, 12, 12},
			fails: map[int]error{1: errMiddle}, wantSizes: []int{1, 1, 1},
			wantFiles: []string{"0.dart", "2.dart"}, wantErr: errMiddle,
		},
		{
			name: "only the first failure comes back", sizes: []int{12, 12, 12},
			fails: map[int]error{1: errMiddle, 2: errLast}, wantSizes: []int{1, 1, 1},
			wantFiles: []string{"0.dart"}, wantErr: errMiddle,
		},
		{
			name: "a timeout stops the run", sizes: []int{12, 12, 12},
			fails: map[int]error{1: slow}, wantSizes: []int{1, 1},
			wantFiles: []string{"0.dart"}, wantErr: context.DeadlineExceeded,
		},
		{
			name: "a cancel stops the run", sizes: []int{12, 12},
			fails: map[int]error{0: stopped}, wantSizes: []int{1}, wantErr: context.Canceled,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			recorder := &batchRecorder{fails: testCase.fails}
			files, err := summarizeBatches(
				t.Context(),
				sizedRequests(testCase.sizes...),
				recorder.run,
			)
			if !errors.Is(err, testCase.wantErr) {
				t.Errorf("err = %v, want %v", err, testCase.wantErr)
			}
			if !slices.Equal(recorder.sizes, testCase.wantSizes) {
				t.Errorf("batches = %v, want %v", recorder.sizes, testCase.wantSizes)
			}
			var got []string
			for path := range files {
				got = append(got, path)
			}
			slices.Sort(got)
			if !slices.Equal(got, testCase.wantFiles) {
				t.Errorf("files = %v, want %v", got, testCase.wantFiles)
			}
		})
	}
}
