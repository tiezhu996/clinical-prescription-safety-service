package policyversion

import "testing"

func TestAllowedTransitionCandidateToActive(t *testing.T) {
	if !AllowedTransition(Candidate, Active) {
		t.Fatal("candidate must activate")
	}
}

func TestActivatorKeepsSingleActiveVersion(t *testing.T) {
	activator := NewActivator([]Version{{"v1", Active}, {"v2", Candidate}})
	if err := activator.Activate("v2"); err != nil {
		t.Fatal(err)
	}
	active := 0
	for _, version := range activator.Versions() {
		if version.State == Active {
			active++
		}
		if version.ID == "v1" && version.State != Retired {
			t.Fatalf("v1=%s", version.State)
		}
	}
	if active != 1 {
		t.Fatalf("active=%d", active)
	}
}

func TestSelectorIgnoresCandidateVersion(t *testing.T) {
	got, err := (Selector{}).Current([]Version{{"v2", Candidate}, {"v1", Active}})
	if err != nil || got.ID != "v1" {
		t.Fatalf("got=%v err=%v", got, err)
	}
}

func TestConsumerKeepsPreviousVersionOnFailure(t *testing.T) {
	consumer := NewConsumer(Version{"v1", Active})
	if got := consumer.Resolve([]Version{{"v2", Candidate}}); got.ID != "v1" {
		t.Fatalf("got=%v", got)
	}
}
