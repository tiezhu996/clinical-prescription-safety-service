package doselimit

func (l *Ledger) Snapshot() map[string]int {
	l.mu.RLock()
	defer l.mu.RUnlock()
	out := make(map[string]int, len(l.used))
	for patient, amount := range l.used {
		out[patient] = amount
	}
	return out
}
