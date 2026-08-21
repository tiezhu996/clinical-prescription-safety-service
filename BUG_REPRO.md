# BUG_REPRO

## Bug

Dose-limit reservations are not updated atomically. A released lease can also release a later reservation, snapshots expose the ledger's internal map, and a failed batch leaves earlier reservations behind. Together these defects can exceed or corrupt a patient's dose quota under concurrent review.

## Trigger

From `backend/`, run:

```bash
go test -race ./internal/doselimit -run '^TestConcurrentReservationsNeverExceedLimit$' -count=1
go test -race ./internal/doselimit -run '^TestLeaseReleaseIsIdempotent$' -count=1
go test -race ./internal/doselimit -run '^TestSnapshotCannotMutateLedger$' -count=1
go test -race ./internal/doselimit -run '^TestBatchFailureRollsBackEarlierLeases$' -count=1
```

## Error

The concurrent reservation test reports a data race in `Ledger.TryReserve` and may record more successful reservations than the configured limit. The other tests report that an old lease released a new reservation, a caller-modified snapshot polluted the ledger, and a failed batch leaked a partial reservation.
