package reviewflow

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"
)

func TestProducerClosesAfterWorkers(t *testing.T) {
	p := NewProducer(3)
	start := make(chan struct{})
	results, failures := p.Run(context.Background(), []Job{{1}, {2}, {3}}, func(_ context.Context, job Job) (Result, error) {
		<-start
		return Result{job.ID}, nil
	})
	close(start)
	out, errs := (&Collector{}).Collect(results, failures)
	if len(out) != 3 || len(errs) != 0 {
		t.Fatalf("got %d results and %d errors", len(out), len(errs))
	}
}

func TestCoordinatorWaitsForEveryWorker(t *testing.T) {
	c := NewCoordinator(4)
	start := make(chan struct{})
	var completed atomic.Int32
	go func() { time.Sleep(10 * time.Millisecond); close(start) }()
	out, errs := c.Execute(context.Background(), []Job{{1}, {2}, {3}, {4}}, func(_ context.Context, job Job) (Result, error) {
		<-start
		completed.Add(1)
		return Result{job.ID}, nil
	})
	if completed.Load() != 4 || len(out) != 4 || len(errs) != 0 {
		t.Fatalf("coordinator returned early")
	}
}

func TestCollectorDrainsResultsAndFailure(t *testing.T) {
	results := make(chan Result, 2)
	failures := make(chan error, 1)
	results <- Result{1}
	results <- Result{2}
	failures <- errors.New("bad rule")
	close(results)
	close(failures)
	out, errs := (&Collector{}).Collect(results, failures)
	if len(out) != 2 || len(errs) != 1 {
		t.Fatalf("collector dropped channel data")
	}
}

func TestFailureSinkNeverBlocksShutdown(t *testing.T) {
	sink := NewFailureSink(1)
	if !sink.Report(errors.New("first")) {
		t.Fatal("first report rejected")
	}
	done := make(chan struct{})
	go func() { sink.Report(errors.New("second")); close(done) }()
	select {
	case <-done:
	case <-time.After(100 * time.Millisecond):
		t.Fatal("failure report blocked shutdown")
	}
}
