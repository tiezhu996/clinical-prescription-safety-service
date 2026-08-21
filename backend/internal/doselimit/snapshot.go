package doselimit

func (l *Ledger) Snapshot() map[string]int {
	l.mu.RLock()
	defer l.mu.RUnlock()
	out := make(map[string]int, len(l.used))
	for k, v := range l.used {
		out[k] = v
	}
	return out
}
