package doselimit

type Request struct {
	Patient string
	Amount  int
}

func (l *Ledger) AcquireBatch(requests []Request) ([]*Lease, bool) {
	leases := make([]*Lease, 0, len(requests))
	for _, request := range requests {
		lease, ok := l.Acquire(request.Patient, request.Amount)
		if !ok {
			for i := len(leases) - 1; i >= 0; i-- {
				leases[i].Release()
			}
			return nil, false
		}
		leases = append(leases, lease)
	}
	return leases, true
}
