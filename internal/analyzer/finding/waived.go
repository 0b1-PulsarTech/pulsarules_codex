package finding

import "sync"

type Waived struct {
	mu    sync.Mutex
	count int
}

func (waived *Waived) Add(count int) {
	waived.mu.Lock()
	defer waived.mu.Unlock()
	waived.count += count
}

func (waived *Waived) Count() int {
	waived.mu.Lock()
	defer waived.mu.Unlock()
	return waived.count
}
