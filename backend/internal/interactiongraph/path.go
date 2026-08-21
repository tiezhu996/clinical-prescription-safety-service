package interactiongraph

func (g *Graph) Neighbors(drug string) []Edge {
	return g.edges[drug]
}
