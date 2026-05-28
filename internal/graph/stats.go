package graph

import "sort"

// Stats holds aggregated metrics about the graph.
type Stats struct {
	NodeCount     int              `json:"node_count"`
	EdgeCount     int              `json:"edge_count"`
	ResolvedEdges int              `json:"resolved_edges"`
	OrphanCount   int              `json:"orphan_count"`
	Components    int              `json:"connected_components"`
	EdgesByType   map[EdgeType]int `json:"edges_by_type"`
	NodesByType   map[string]int   `json:"nodes_by_type"`
}

// Stats computes aggregated metrics about the graph.
func (g *BrainGraph) Stats() Stats {
	g.mu.RLock()
	defer g.mu.RUnlock()

	s := Stats{
		NodeCount:   len(g.nodes),
		EdgeCount:   len(g.edges),
		EdgesByType: make(map[EdgeType]int),
		NodesByType: make(map[string]int),
	}
	for _, e := range g.edges {
		s.EdgesByType[e.Type]++
		if e.Resolved {
			s.ResolvedEdges++
		}
	}
	for _, n := range g.nodes {
		s.NodesByType[n.FileType]++
		if n.Degree() == 0 {
			s.OrphanCount++
		}
	}
	s.Components = len(g.connectedComponentsLocked())
	return s
}

// Hub bundles a node with its degree for use as a JSON response type.
type Hub struct {
	Path      string `json:"path"`
	Name      string `json:"name"`
	FileType  string `json:"file_type"`
	Degree    int    `json:"degree"`
	InDegree  int    `json:"in_degree"`
	OutDegree int    `json:"out_degree"`
}

// Hubs returns the n most-connected nodes in descending degree order.
// n <= 0 returns all non-orphan nodes.
func (g *BrainGraph) Hubs(n int) []Hub {
	g.mu.RLock()
	defer g.mu.RUnlock()

	hubs := make([]Hub, 0, len(g.nodes))
	for _, node := range g.nodes {
		if node.Degree() == 0 {
			continue
		}
		hubs = append(hubs, Hub{
			Path:      node.Path,
			Name:      node.Name(),
			FileType:  node.FileType,
			Degree:    node.Degree(),
			InDegree:  node.InDegree(),
			OutDegree: node.OutDegree(),
		})
	}
	sort.Slice(hubs, func(i, j int) bool {
		if hubs[i].Degree != hubs[j].Degree {
			return hubs[i].Degree > hubs[j].Degree
		}
		return hubs[i].Path < hubs[j].Path // stable tie-break
	})

	if n > 0 && n < len(hubs) {
		hubs = hubs[:n]
	}
	return hubs
}

// Orphans returns nodes with no incoming or outgoing edges, sorted by path.
func (g *BrainGraph) Orphans() []*Node {
	g.mu.RLock()
	defer g.mu.RUnlock()

	var out []*Node
	for _, n := range g.nodes {
		if n.Degree() == 0 {
			out = append(out, n)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Path < out[j].Path })
	return out
}

// ConnectedComponents runs a Union-Find over the undirected shadow of the
// graph and returns the components as slices of paths. Components are sorted
// by size (largest first).
func (g *BrainGraph) ConnectedComponents() [][]string {
	g.mu.RLock()
	defer g.mu.RUnlock()
	return g.connectedComponentsLocked()
}

// connectedComponentsLocked assumes the caller holds at least a read lock.
func (g *BrainGraph) connectedComponentsLocked() [][]string {
	parent := make(map[string]string, len(g.nodes))
	for path := range g.nodes {
		parent[path] = path
	}

	var find func(x string) string
	find = func(x string) string {
		if parent[x] != x {
			parent[x] = find(parent[x]) // path compression
		}
		return parent[x]
	}
	union := func(a, b string) {
		ra, rb := find(a), find(b)
		if ra != rb {
			parent[ra] = rb
		}
	}

	for _, e := range g.edges {
		if _, ok := parent[e.Target]; !ok {
			continue // ignore unresolved edges
		}
		union(e.Source, e.Target)
	}

	groups := make(map[string][]string)
	for path := range g.nodes {
		root := find(path)
		groups[root] = append(groups[root], path)
	}

	out := make([][]string, 0, len(groups))
	for _, members := range groups {
		sort.Strings(members)
		out = append(out, members)
	}
	sort.Slice(out, func(i, j int) bool { return len(out[i]) > len(out[j]) })
	return out
}
