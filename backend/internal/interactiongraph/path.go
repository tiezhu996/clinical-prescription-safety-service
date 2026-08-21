package interactiongraph

func (g *Graph) Neighbors(drug string) []Edge {
	return append([]Edge(nil), g.edges[drug]...)
}
