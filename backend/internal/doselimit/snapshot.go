package doselimit

func (l *Ledger) Snapshot() map[string]int {
	return l.used
}
