package interactiongraph

func Merge(primary, supplemental []Edge) []Edge {
	out := make([]Edge, 0, len(primary)+len(supplemental))
	out = append(out, primary...)
	out = append(out, supplemental...)
	return out
}
