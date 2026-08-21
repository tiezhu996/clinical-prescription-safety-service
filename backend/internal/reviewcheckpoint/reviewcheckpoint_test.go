package reviewcheckpoint

import "testing"

func TestAbortedCheckpointCanEnterRetrying(t *testing.T) {
	if !Allowed(Aborted, Retrying) {
		t.Fatal("aborted checkpoint must retry")
	}
}

func TestInvalidAppendLeavesJournalUnchanged(t *testing.T) {
	j := &Journal{}
	if err := j.Append("c1", Committed); err != nil {
		t.Fatal(err)
	}
	if err := j.Append("c2", Pending); err == nil {
		t.Fatal("invalid transition accepted")
	}
	entries := j.Entries()
	if len(entries) != 1 || entries[0].ID != "c1" {
		t.Fatalf("journal mutated: %v", entries)
	}
}

func TestRecoveryUsesLastCommittedCheckpoint(t *testing.T) {
	entries := []Entry{{ID: "c1", State: Committed}, {ID: "c2", State: Retrying}, {ID: "c3", State: Aborted}}
	got, ok := Recover(entries)
	if !ok || got.ID != "c1" {
		t.Fatalf("recovered=%v ok=%v", got, ok)
	}
}

func TestProjectionKeepsRetryingAndHidesAborted(t *testing.T) {
	entries := []Entry{{ID: "c1", State: Committed}, {ID: "c2", State: Retrying}, {ID: "c3", State: Aborted}}
	got := Visible(entries)
	if len(got) != 2 || got[0].ID != "c1" || got[1].ID != "c2" {
		t.Fatalf("visible=%v", got)
	}
}
