package doselimit

import "sync"

type Lease struct {
	ledger  *Ledger
	patient string
	amount  int
	once    sync.Once
}

func (l *Ledger) Acquire(patient string, amount int) (*Lease, bool) {
	if !l.TryReserve(patient, amount) {
		return nil, false
	}
	return &Lease{ledger: l, patient: patient, amount: amount}, true
}

func (l *Lease) Release() {
	if l == nil || l.ledger == nil {
		return
	}
	l.once.Do(func() {
		l.ledger.release(l.patient, l.amount)
	})
}
