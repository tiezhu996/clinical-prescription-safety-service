# BUG_REPRO

## Bug

The interaction graph stores and returns caller-owned slices. Filtering compacts an input slice in place, while merging can reuse the primary slice's spare capacity. These aliases allow later rule updates or caller edits to rewrite previously loaded graph relationships.

## Trigger

From `backend/`, run:

```bash
go test ./internal/interactiongraph -run '^TestGraphOwnsInsertedEdges$' -count=1
go test ./internal/interactiongraph -run '^TestNeighborsCannotRewriteGraph$' -count=1
go test ./internal/interactiongraph -run '^TestActiveDoesNotCompactCallerSlice$' -count=1
go test ./internal/interactiongraph -run '^TestMergeDoesNotUsePrimaryCapacity$' -count=1
```

## Error

The buggy graph reports changed stored risks after the original or returned slice is edited. The filter test shows the caller's input reordered in place, and the merge test shows the primary relationship overwritten through shared capacity.
