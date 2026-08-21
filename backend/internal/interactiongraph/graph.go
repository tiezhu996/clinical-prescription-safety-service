package interactiongraph

type Edge struct {
	Drug string
	Risk int
}

type Graph struct {
	edges map[string][]Edge
}

func New() *Graph { return &Graph{edges: make(map[string][]Edge)} }

func (g *Graph) Put(drug string, edges []Edge) {
	cp := make([]Edge, len(edges))
	copy(cp, edges)
	g.edges[drug] = cp
}
