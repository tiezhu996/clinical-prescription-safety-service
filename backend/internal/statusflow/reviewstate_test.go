package reviewstate

import "testing"

func TestCanTransitionRetryingToPassed(t *testing.T) {
	if !CanTransition(Retrying, Passed) {
		t.Fatal("retrying must transition to passed")
	}
}

func TestMachineRejectsIllegalTransition(t *testing.T) {
	machine := NewMachine(Queued)
	if err := machine.Apply(Passed); err == nil || machine.State() != Queued {
		t.Fatalf("state=%s err=%v", machine.State(), err)
	}
}

func TestProjectionIncludesRetrying(t *testing.T) {
	if !(Projection{}).InProgress(Retrying) {
		t.Fatal("retrying disappeared from in-progress projection")
	}
}

func TestRecoveryWritesPassedAfterRetry(t *testing.T) {
	machine := NewMachine(Retrying)
	if err := (Recovery{}).CompleteRetry(machine); err != nil || machine.State() != Passed {
		t.Fatalf("state=%s err=%v", machine.State(), err)
	}
}
