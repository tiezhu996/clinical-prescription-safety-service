package evidence

import (
	"reflect"
	"testing"
)

func TestFilterActiveDoesNotMutateInput(t *testing.T) {
	input := []Evidence{{"A", true}, {"B", false}, {"C", true}}
	want := append([]Evidence(nil), input...)
	got := FilterActive(input)
	if !reflect.DeepEqual(input, want) || len(got) != 2 {
		t.Fatalf("input=%v got=%v", input, got)
	}
}

func TestEvidenceCaptureOwnsBackingArray(t *testing.T) {
	input := []Evidence{{"A", true}}
	var snapshot Snapshot
	snapshot.Capture(input)
	input[0].Code = "changed"
	got := snapshot.Items()
	got[0].Code = "caller"
	if snapshot.Items()[0].Code != "A" {
		t.Fatalf("snapshot aliases input or caller")
	}
}

func TestMergeDoesNotForkAliases(t *testing.T) {
	left := make([]Evidence, 1, 4)
	left[0] = Evidence{"A", true}
	merged := Merge(left, []Evidence{{"B", true}})
	merged[0].Code = "changed"
	if left[0].Code != "A" {
		t.Fatalf("merge modified left input")
	}
}

func TestEncoderPreservesEvidenceOrder(t *testing.T) {
	input := []Evidence{{"B", true}, {"A", true}}
	before := append([]Evidence(nil), input...)
	if _, err := (Encoder{}).Encode(input); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(input, before) {
		t.Fatalf("encoder reordered caller slice: %v", input)
	}
}
