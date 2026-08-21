# BUG_REPRO

## Bug

Cancellation and deadlines are detached from external knowledge checks. A canceled review can keep retrying in the background, cancellation can be returned as success, and a batch failure does not reliably stop sibling lookups.

## Trigger

From `backend/`, run:

```bash
go test ./internal/externalcheck -run '^TestEntryPropagatesCancellation$' -count=1
go test ./internal/externalcheck -run '^TestClientDoesNotReuseExpiredContext$' -count=1
go test ./internal/externalcheck -run '^TestRetryerStopsOnContextDone$' -count=1
go test ./internal/externalcheck -run '^TestBatchCheckerCancelsSiblings$' -count=1
```

## Error

The buggy baseline reports cancellation as a successful empty result, continues retry attempts after the context is done, and leaves sibling operations running. Representative failures include:

```text
--- FAIL: TestRetryerStopsOnContextDone
    externalcheck_test.go:48: err=temporary calls=10
--- FAIL: TestBatchCheckerCancelsSiblings
    externalcheck_test.go:70: err=lookup failed canceled=0
```
