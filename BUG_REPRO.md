# BUG_REPRO

## Bug

An empty guardrail configuration leaves maps and providers in unusable zero-value states. The first rule registration can panic, while typed-nil providers and missing risk sources are not reported consistently.

## Trigger

From `backend/`, run:

```bash
go test ./internal/guardrail -run '^TestLoaderInitializesDefaultTables$' -count=1
go test ./internal/guardrail -run '^TestNewProviderReturnsNilInterface$' -count=1
go test ./internal/guardrail -run '^TestValidatorRejectsMissingProvider$' -count=1
go test ./internal/guardrail -run '^TestRegistryLazilyInitializesRules$' -count=1
```

## Error

The registry path fails with:

```text
panic: assignment to entry in nil map [recovered, repanicked]

goroutine 6 [running]:
testing.tRunner.func1.2(...)
testing.tRunner.func1()
panic(...)
github.com/rxcheck/rxcheck/internal/guardrail.(*Registry).Register(...)
    internal/guardrail/registry.go:6
```

The other target tests report uninitialized default tables, a non-nil interface containing a nil provider, and a missing provider that is accepted without an error.
