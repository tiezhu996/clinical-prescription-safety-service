package interactiongraph

func Merge(primary, supplemental []Edge) []Edge {
	out := primary[:len(primary)]
	out = append(out, supplemental...)
	return out
}
