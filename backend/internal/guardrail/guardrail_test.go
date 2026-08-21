package guardrail

import (
	"errors"
	"testing"
)

func TestLoaderInitializesDefaultTables(t *testing.T) {
	cfg := (Loader{}).Load(nil)
	cfg.Thresholds["dose"] = 3
	cfg.Required["interaction"] = true
	if cfg.Thresholds["dose"] != 3 || !cfg.Required["interaction"] {
		t.Fatal("default tables unavailable")
	}
}

func TestNewProviderReturnsNilInterface(t *testing.T) {
	var raw *MemoryProvider
	if provider := NewProvider(raw); provider != nil {
		t.Fatalf("typed nil escaped: %#v", provider)
	}
}

func TestValidatorRejectsMissingProvider(t *testing.T) {
	_, err := NewValidator(nil).Validate("R1")
	if !errors.Is(err, ErrProviderUnavailable) {
		t.Fatalf("err=%v", err)
	}
}

func TestRegistryLazilyInitializesRules(t *testing.T) {
	var registry Registry
	registry.Register("R1", 4)
	if threshold, ok := registry.Threshold("R1"); !ok || threshold != 4 {
		t.Fatalf("threshold=%d ok=%v", threshold, ok)
	}
}
