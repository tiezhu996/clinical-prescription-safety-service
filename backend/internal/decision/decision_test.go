package decision

import (
	"errors"
	"testing"
)

func TestWrapCausePreservesTemporaryFailure(t *testing.T) {
	if err := WrapCause("interaction", ErrTemporary); !errors.Is(err, ErrTemporary) {
		t.Fatalf("err=%v", err)
	}
}

func TestAggregatorRetainsPartialResultsAndError(t *testing.T) {
	decision := (Aggregator{}).Combine([][]Finding{{{"dose", 2}}, {{"allergy", 5}}}, []error{ErrTemporary})
	if len(decision.Findings) != 2 || !errors.Is(decision.Err, ErrTemporary) {
		t.Fatalf("decision=%+v", decision)
	}
}

func TestSeverityOfWrappedFailure(t *testing.T) {
	if got := SeverityOf(WrapCause("knowledge", ErrTemporary)); got != SeverityTemporary {
		t.Fatalf("severity=%s", got)
	}
}

func TestDecisionResponderDoesNotPassPartialFailure(t *testing.T) {
	decision := Decision{Findings: []Finding{{"dose", 3}}, Err: WrapCause("knowledge", ErrTemporary)}
	response := (DecisionResponder{}).Map(decision)
	if response.Passed || response.Status != 503 || len(response.Findings) != 1 {
		t.Fatalf("response=%+v", response)
	}
}
