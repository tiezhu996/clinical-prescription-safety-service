package interactiongraph

import "testing"

func TestGraphOwnsInsertedEdges(t *testing.T) {
	g := New()
	edges := []Edge{{Drug: "B", Risk: 3}}
	g.Put("A", edges)
	edges[0].Risk = 9
	if got := g.Neighbors("A")[0].Risk; got != 3 {
		t.Fatalf("stored risk=%d", got)
	}
}

func TestNeighborsCannotRewriteGraph(t *testing.T) {
	g := New()
	g.Put("A", []Edge{{Drug: "B", Risk: 4}})
	view := g.Neighbors("A")
	view[0].Risk = 1
	if got := g.Neighbors("A")[0].Risk; got != 4 {
		t.Fatalf("graph polluted: %d", got)
	}
}

func TestActiveDoesNotCompactCallerSlice(t *testing.T) {
	edges := []Edge{{Drug: "B", Risk: 1}, {Drug: "C", Risk: 5}}
	got := Active(edges, 3)
	if len(got) != 1 || got[0].Drug != "C" {
		t.Fatalf("active=%v", got)
	}
	if edges[0].Drug != "B" || edges[1].Drug != "C" {
		t.Fatalf("input changed: %v", edges)
	}
}

func TestMergeDoesNotUsePrimaryCapacity(t *testing.T) {
	primary := make([]Edge, 1, 4)
	primary[0] = Edge{Drug: "B", Risk: 2}
	merged := Merge(primary, []Edge{{Drug: "C", Risk: 5}})
	merged[0].Risk = 9
	if primary[0].Risk != 2 {
		t.Fatalf("primary changed: %v", primary)
	}
}
