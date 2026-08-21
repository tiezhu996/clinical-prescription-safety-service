# BUG_REPRO

## Bug

The missing-rule sentinel loses its error chain while it crosses the rule lookup, classification, response, and retry layers. A missing clinical rule is therefore treated as a system failure and retried.

## Trigger

From `backend/`, run:

```bash
go test ./internal/rulelookup -run '^TestRepositoryPreservesRuleNotFound$' -count=1
go test ./internal/rulelookup -run '^TestClassifierRecognizesWrappedNotFound$' -count=1
go test ./internal/rulelookup -run '^TestResponderMapsMissingRule$' -count=1
go test ./internal/rulelookup -run '^TestRetryPolicySkipsMissingRule$' -count=1
```

## Error

The buggy baseline reports:

```text
--- FAIL: TestRepositoryPreservesRuleNotFound
    rulelookup_test.go:12: missing error chain: lookup R404: rule not found
--- FAIL: TestClassifierRecognizesWrappedNotFound
    rulelookup_test.go:19: class=system
--- FAIL: TestResponderMapsMissingRule
    rulelookup_test.go:25: status=500
--- FAIL: TestRetryPolicySkipsMissingRule
    rulelookup_test.go:31: missing rule must not retry
```
