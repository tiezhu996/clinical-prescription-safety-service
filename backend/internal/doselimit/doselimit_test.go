package doselimit

import (
	"sync"
	"testing"
)

func TestConcurrentReservationsNeverExceedLimit(t *testing.T) {
	ledger := NewLedger(10)
	start := make(chan struct{})
	var wg sync.WaitGroup
	wins := 0
	var winsMu sync.Mutex
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			if ledger.TryReserve("p1", 1) {
				winsMu.Lock()
				wins++
				winsMu.Unlock()
			}
		}()
	}
	close(start)
	wg.Wait()
	if wins != 10 || ledger.Snapshot()["p1"] != 10 {
		t.Fatalf("wins=%d snapshot=%v", wins, ledger.Snapshot())
	}
}

func TestLeaseReleaseIsIdempotent(t *testing.T) {
	ledger := NewLedger(5)
	oldLease, ok := ledger.Acquire("p2", 5)
	if !ok {
		t.Fatal("acquire failed")
	}
	oldLease.Release()
	newLease, ok := ledger.Acquire("p2", 5)
	if !ok {
		t.Fatal("reacquire failed")
	}
	defer newLease.Release()
	oldLease.Release()
	if got := ledger.Snapshot()["p2"]; got != 5 {
		t.Fatalf("old lease released a new reservation: %d", got)
	}
}

func TestSnapshotCannotMutateLedger(t *testing.T) {
	ledger := NewLedger(10)
	ledger.TryReserve("p3", 3)
	view := ledger.Snapshot()
	view["p3"] = 9
	if got := ledger.Snapshot()["p3"]; got != 3 {
		t.Fatalf("ledger polluted: %d", got)
	}
}

func TestBatchFailureRollsBackEarlierLeases(t *testing.T) {
	ledger := NewLedger(5)
	leasing, ok := ledger.AcquireBatch([]Request{{Patient: "p4", Amount: 3}, {Patient: "p4", Amount: 3}})
	if ok || leasing != nil {
		t.Fatalf("unexpected success: %#v", leasing)
	}
	if got := ledger.Snapshot()["p4"]; got != 0 {
		t.Fatalf("partial reservation leaked: %d", got)
	}
}
