# BUG_REPRO

## Bug

Prescription policy hot reloads expose mutable snapshot state while the generation counter is updated without complete synchronization. Concurrent publishing and evaluation can race and can change a previously returned snapshot.

## Trigger

From `backend/`, run:

```bash
go test -race ./internal/policycache -run '^TestSnapshotStoreConcurrentIsolation$' -count=1
go test -race ./internal/policycache -run '^TestRuleIndexSnapshotConcurrentRead$' -count=1
go test -race ./internal/policycache -run '^TestEvaluatorUsesImmutableSnapshot$' -count=1
go test -race ./internal/policycache -run '^TestPublisherSerializesGeneration$' -count=1
```

## Error

The buggy snapshot reports a race such as:

```text
WARNING: DATA RACE
Read at 0x00c00000c298 by goroutine 40:
  github.com/rxcheck/rxcheck/internal/policycache.(*Publisher).Publish()
      internal/policycache/publisher.go:15
Previous write at 0x00c00000c298 by goroutine 37:
  github.com/rxcheck/rxcheck/internal/policycache.(*Publisher).Publish()
      internal/policycache/publisher.go:15
```

The package tests fail when a loaded snapshot is mutated, an index snapshot is read while it is updated, or duplicate generation values are published.
