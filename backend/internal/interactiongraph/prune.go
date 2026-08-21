package interactiongraph

func Active(edges []Edge, minimum int) []Edge {
	out := edges[:0]
	for _, edge := range edges {
		if edge.Risk >= minimum {
			out = append(out, edge)
		}
	}
	return out
}
