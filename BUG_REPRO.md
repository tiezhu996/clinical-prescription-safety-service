# BUG_REPRO

## Bug

A partial knowledge-check failure loses its typed error chain, is assigned the wrong severity, discards successful findings, and can still be returned as a passed prescription decision.

## Trigger

From `backend/`, run:

```bash
go test ./internal/decision -run '^TestWrapCausePreservesTemporaryFailure$' -count=1
go test ./internal/decision -run '^TestAggregatorRetainsPartialResultsAndError$' -count=1
go test ./internal/decision -run '^TestSeverityOfWrappedFailure$' -count=1
go test ./internal/decision -run '^TestDecisionResponderDoesNotPassPartialFailure$' -count=1
```

## Error

The buggy baseline fails to preserve the temporary-failure sentinel and drops partial findings. The response test reports a successful result despite the failed knowledge source:

```text
--- FAIL: TestDecisionResponderDoesNotPassPartialFailure
    decision_test.go:31: response={Status:200 Findings:[{Code:dose Risk:3}] Passed:true}
```
