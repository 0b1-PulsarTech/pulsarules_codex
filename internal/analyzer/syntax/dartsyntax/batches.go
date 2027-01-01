package dartsyntax

import (
	"context"
	"errors"
	"maps"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

type runBatch func(ctx context.Context, part []request) (map[string]*syntax.File, error)

func summarizeBatches(
	ctx context.Context, requests []request, run runBatch,
) (map[string]*syntax.File, error) {
	files := make(map[string]*syntax.File, len(requests))
	var first error
	for len(requests) > 0 {
		size := batchLen(requests)
		read, err := run(ctx, requests[:size])
		requests = requests[size:]
		maps.Copy(files, read)
		if err == nil {
			continue
		}
		if first == nil {
			first = err
		}
		// A slow or cancelled run would be slow again in every batch that follows.
		if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
			break
		}
	}
	return files, first
}

func batchLen(requests []request) int {
	// Time and memory of the helper follow the bytes it is sent, and this cut takes about 5 s.
	const batchBytes = 12 << 20
	held := len(requests[0].Content)
	for idx := 1; idx < len(requests); idx++ {
		held += len(requests[idx].Content)
		if held > batchBytes {
			return idx
		}
	}
	return len(requests)
}
