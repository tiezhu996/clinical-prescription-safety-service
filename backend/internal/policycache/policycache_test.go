package policycache

import (
	"fmt"
	"sync"
	"testing"
)

func TestSnapshotStoreConcurrentIsolation(t *testing.T) {
	store := NewSnapshotStore(map[string][]string{"A": {"r1"}})
	start := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(2)
	go func() { defer wg.Done(); <-start; store.Replace(map[string][]string{"A": {"r2"}}) }()
	go func() { defer wg.Done(); <-start; snap := store.Load(); snap["A"][0] = "caller-change" }()
	close(start)
	wg.Wait()
	if got := store.Load()["A"][0]; got == "caller-change" {
		t.Fatalf("caller mutated store snapshot")
	}
}

func TestRuleIndexSnapshotConcurrentRead(t *testing.T) {
	idx := NewRuleIndex()
	for n := 0; n < 100; n++ {
		idx.Put(fmt.Sprintf("seed-%d", n), n)
	}
	start := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		<-start
		for n := 0; n < 5000; n++ {
			idx.Put(fmt.Sprintf("R%d", n), n)
		}
	}()
	go func() {
		defer wg.Done()
		<-start
		for n := 0; n < 5000; n++ {
			for range idx.Snapshot() {
			}
		}
	}()
	close(start)
	wg.Wait()
	if len(idx.Snapshot()) != 5100 {
		t.Fatalf("index lost concurrent updates")
	}
}

func TestEvaluatorUsesImmutableSnapshot(t *testing.T) {
	store := NewSnapshotStore(map[string][]string{"A": {"old"}})
	eval := NewEvaluator(store)
	got := eval.Evaluate([]string{"A"})
	got[0] = "caller-change"
	if store.Load()["A"][0] == "caller-change" {
		t.Fatal("evaluator exposed the store backing array")
	}
	store.Replace(map[string][]string{"A": {"new"}})
	if got[0] != "caller-change" {
		t.Fatalf("evaluation changed after publish: %v", got)
	}
}

func TestPublisherSerializesGeneration(t *testing.T) {
	p := NewPublisher(NewSnapshotStore(nil))
	start := make(chan struct{})
	values := make(chan uint64, 40)
	var wg sync.WaitGroup
	for n := 0; n < 40; n++ {
		wg.Add(1)
		go func(n int) { defer wg.Done(); <-start; values <- p.Publish(map[string][]string{"A": {fmt.Sprint(n)}}) }(n)
	}
	close(start)
	wg.Wait()
	close(values)
	seen := map[uint64]bool{}
	for v := range values {
		seen[v] = true
	}
	if len(seen) != 40 || !seen[40] {
		t.Fatalf("generation publication was not serialized: %v", seen)
	}
}
