package rulelookup

import (
	"errors"
	"fmt"
	"testing"
)

func TestRepositoryPreservesRuleNotFound(t *testing.T) {
	_, err := NewRepository(nil).Find("R404")
	if !errors.Is(err, ErrRuleNotFound) {
		t.Fatalf("missing error chain: %v", err)
	}
}

func TestClassifierRecognizesWrappedNotFound(t *testing.T) {
	err := fmt.Errorf("service: %w", ErrRuleNotFound)
	if got := (Classifier{}).Classify(err); got != ClassMissing {
		t.Fatalf("class=%s", got)
	}
}

func TestResponderMapsMissingRule(t *testing.T) {
	if got := NewResponder().Status(fmt.Errorf("query: %w", ErrRuleNotFound)); got != 404 {
		t.Fatalf("status=%d", got)
	}
}

func TestRetryPolicySkipsMissingRule(t *testing.T) {
	if (RetryPolicy{}).ShouldRetry(fmt.Errorf("query: %w", ErrRuleNotFound)) {
		t.Fatal("missing rule must not retry")
	}
}
