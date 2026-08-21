# BUG_REPRO

## Bug

The review checkpoint state machine rejects retries after an abort, mutates the journal before validating a transition, recovers from the newest entry even when it is uncommitted, and exposes aborted entries instead of retrying entries in the visible projection.

## Trigger

From `backend/`, run:

```bash
go test ./internal/reviewcheckpoint -run '^TestAbortedCheckpointCanEnterRetrying$' -count=1
go test ./internal/reviewcheckpoint -run '^TestInvalidAppendLeavesJournalUnchanged$' -count=1
go test ./internal/reviewcheckpoint -run '^TestRecoveryUsesLastCommittedCheckpoint$' -count=1
go test ./internal/reviewcheckpoint -run '^TestProjectionKeepsRetryingAndHidesAborted$' -count=1
```

## Error

The buggy implementation reports that an aborted checkpoint cannot retry, leaves an invalid pending entry in the journal, restores an aborted checkpoint instead of the last committed one, and returns aborted records in the visible work list while omitting retrying records.
