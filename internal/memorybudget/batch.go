package memorybudget

import (
	"os"
	"strconv"
)

func ParseBatch() uint64 {
	availableMemory, err := Available()
	return parseBatch(os.Getenv("PULSARULES_PARSE_BATCH_BYTES"), availableMemory, err)
}

func parseBatch(override string, availableMemory uint64, unknown error) uint64 {
	if limit, err := strconv.ParseUint(override, 10, 64); err == nil {
		return limit
	}
	// A syntax tree weighs many times its source, so a batch is a small slice of the memory.
	const ceiling, share = 4 << 20, 256
	if unknown != nil {
		return ceiling
	}
	return min(availableMemory/share, ceiling)
}
