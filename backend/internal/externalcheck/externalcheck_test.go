package externalcheck

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"
)

func TestEntryPropagatesCancellation(t *testing.T) {
	client := NewClient(func(ctx context.Context, _ string) (string, error) { <-ctx.Done(); return "", ctx.Err() })
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	result := make(chan error, 1)
	go func() { _, err := NewEntry(client).Check(ctx, "R1"); result <- err }()
	select {
	case err := <-result:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("err=%v", err)
		}
	case <-time.After(100 * time.Millisecond):
		t.Fatal("entry did not propagate cancellation")
	}
}

func TestClientDoesNotReuseExpiredContext(t *testing.T) {
	client := NewClient(func(ctx context.Context, code string) (string, error) { return code, ctx.Err() })
	old, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := client.Lookup(old, "old"); !errors.Is(err, context.Canceled) {
		t.Fatalf("old err=%v", err)
	}
	if got, err := client.Lookup(context.Background(), "new"); err != nil || got != "new" {
		t.Fatalf("new got=%q err=%v", got, err)
	}
}

func TestRetryerStopsOnContextDone(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	var calls atomic.Int32
	err := (Retryer{Attempts: 10, Delay: time.Millisecond}).Do(ctx, func(context.Context) error {
		calls.Add(1)
		cancel()
		return errors.New("temporary")
	})
	if !errors.Is(err, context.Canceled) || calls.Load() != 1 {
		t.Fatalf("err=%v calls=%d", err, calls.Load())
	}
}

func TestBatchCheckerCancelsSiblings(t *testing.T) {
	var canceled atomic.Int32
	client := NewClient(func(ctx context.Context, code string) (string, error) {
		if code == "bad" {
			return "", errors.New("lookup failed")
		}
		select {
		case <-ctx.Done():
			if errors.Is(ctx.Err(), context.Canceled) {
				canceled.Add(1)
			}
			return "", ctx.Err()
		case <-time.After(100 * time.Millisecond):
			return "", errors.New("sibling was not canceled")
		}
	})
	_, err := NewBatchChecker(client).CheckAll(context.Background(), []string{"wait-a", "bad", "wait-b"})
	if err == nil || canceled.Load() != 2 {
		t.Fatalf("err=%v canceled=%d", err, canceled.Load())
	}
}
