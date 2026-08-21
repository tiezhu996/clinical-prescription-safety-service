package interactiongraph

func Active(edges []Edge, minimum int) []Edge {
	out := make([]Edge, 0, len(edges))
	for _, edge := range edges {
		if edge.Risk >= minimum {
			out = append(out, edge)
		}
	}
	return out
}
