# BUG_REPRO

## Bug

A failed batch review does not complete its cleanup contract. Input handles remain open, transactions commit on failure, leases are not released, partial work is not undone, and cleanup errors can hide the primary review error.

## Trigger

From `backend/`, run:

```bash
go test ./internal/batchreview -run '^TestSourceReaderClosesEachItemPromptly$' -count=1
go test ./internal/batchreview -run '^TestTransactionRunnerPreservesPrimaryError$' -count=1
go test ./internal/batchreview -run '^TestLeaseGuardReleasesOnFailure$' -count=1
go test ./internal/batchreview -run '^TestRunnerRollsBackPartialBatch$' -count=1
```

## Error

The buggy baseline keeps multiple source handles open and reports state such as:

```text
err=<nil> rolled=false committed=true
released=false
undone=[]
```

The returned error may be replaced by a later commit or cleanup result instead of preserving the original review failure.
