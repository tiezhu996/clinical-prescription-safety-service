# BUG_REPRO

## Bug

Policy version activation violates the version-state contract. Candidate versions cannot activate correctly, more than one active version can remain visible, selectors can expose candidates, and a failed switch clears the previously usable version.

## Trigger

From `backend/`, run:

```bash
go test ./internal/versiongate -run '^TestAllowedTransitionCandidateToActive$' -count=1
go test ./internal/versiongate -run '^TestActivatorKeepsSingleActiveVersion$' -count=1
go test ./internal/versiongate -run '^TestSelectorIgnoresCandidateVersion$' -count=1
go test ./internal/versiongate -run '^TestConsumerKeepsPreviousVersionOnFailure$' -count=1
```

## Error

The buggy baseline reports:

```text
--- FAIL: TestAllowedTransitionCandidateToActive
    policyversion_test.go:7: candidate must activate
--- FAIL: TestActivatorKeepsSingleActiveVersion
    policyversion_test.go:14: version v2 cannot activate
--- FAIL: TestSelectorIgnoresCandidateVersion
    policyversion_test.go:33: got={v2 candidate} err=<nil>
--- FAIL: TestConsumerKeepsPreviousVersionOnFailure
    policyversion_test.go:40: got={v2 candidate}
```
