package interactiongraph

func (g *Graph) Neighbors(drug string) []Edge {
	stored := g.edges[drug]
	cp := make([]Edge, len(stored))
	copy(cp, stored)
	return cp
}
