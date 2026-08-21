package doselimit

import "sync"

type Ledger struct {
	mu    sync.RWMutex
	limit int
	used  map[string]int
}

func NewLedger(limit int) *Ledger {
	return &Ledger{limit: limit, used: make(map[string]int)}
}

func (l *Ledger) TryReserve(patient string, amount int) bool {
	if amount <= 0 {
		return false
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.used[patient]+amount > l.limit {
		return false
	}
	l.used[patient] += amount
	return true
}

func (l *Ledger) release(patient string, amount int) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.used[patient] -= amount
	if l.used[patient] <= 0 {
		delete(l.used, patient)
	}
}
