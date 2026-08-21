package doselimit

type Lease struct {
	ledger  *Ledger
	patient string
	amount  int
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
	l.ledger.release(l.patient, l.amount)
}
