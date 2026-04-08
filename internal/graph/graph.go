package graph

import "regexp"

var idCleanRe = regexp.MustCompile(`[^a-zA-Z0-9]+`)

// MakeID generates a stable, collision-resistant node ID from name parts.
// Example: MakeID("myfile", "MyClass") → "myfile_myclass"
func MakeID(parts ...string) string {
	var filtered []string
	for _, p := range parts {
		p = trimChars(p, "_.")
		if p != "" {
			filtered = append(filtered, p)
		}
	}
	combined := join(filtered, "_")
	cleaned := idCleanRe.ReplaceAllString(combined, "_")
	cleaned = trimChars(cleaned, "_")
	return toLower(cleaned)
}

// Graph is an in-memory undirected graph with node/edge attributes.
type Graph struct {
	nodes      map[string]Node
	adj        map[string]map[string][]Edge // adjacency: nodeA -> nodeB -> edges
	hyperedges []Hyperedge
}

// NewGraph creates an empty graph.
func NewGraph() *Graph {
	return &Graph{
		nodes: make(map[string]Node),
		adj:   make(map[string]map[string][]Edge),
	}
}

// AddNode adds or updates a node. Last write wins for attributes.
func (g *Graph) AddNode(n Node) {
	g.nodes[n.ID] = n
	if g.adj[n.ID] == nil {
		g.adj[n.ID] = make(map[string][]Edge)
	}
}

// AddEdge adds an edge. Skips if source or target is missing.
func (g *Graph) AddEdge(e Edge) {
	if _, ok := g.nodes[e.Source]; !ok {
		return
	}
	if _, ok := g.nodes[e.Target]; !ok {
		return
	}
	if e.Src == "" {
		e.Src = e.Source
	}
	if e.Tgt == "" {
		e.Tgt = e.Target
	}
	if e.Weight == 0 {
		e.Weight = 1.0
	}
	if g.adj[e.Source] == nil {
		g.adj[e.Source] = make(map[string][]Edge)
	}
	if g.adj[e.Target] == nil {
		g.adj[e.Target] = make(map[string][]Edge)
	}
	g.adj[e.Source][e.Target] = append(g.adj[e.Source][e.Target], e)
	g.adj[e.Target][e.Source] = append(g.adj[e.Target][e.Source], e)
}

// NodeCount returns the number of nodes.
func (g *Graph) NodeCount() int { return len(g.nodes) }

// EdgeCount returns the number of unique edges (undirected).
func (g *Graph) EdgeCount() int {
	count := 0
	seen := make(map[[2]string]bool)
	for src, neighbors := range g.adj {
		for tgt, edges := range neighbors {
			key := edgeKey(src, tgt)
			if !seen[key] {
				count += len(edges)
				seen[key] = true
			}
		}
	}
	return count
}

// Degree returns the degree of a node.
func (g *Graph) Degree(nodeID string) int {
	count := 0
	for _, edges := range g.adj[nodeID] {
		count += len(edges)
	}
	return count
}

// Nodes returns all nodes.
func (g *Graph) Nodes() map[string]Node { return g.nodes }

// Node returns a single node by ID.
func (g *Graph) Node(id string) (Node, bool) {
	n, ok := g.nodes[id]
	return n, ok
}

// Neighbors returns IDs of all neighbors.
func (g *Graph) Neighbors(nodeID string) []string {
	var result []string
	for neighbor := range g.adj[nodeID] {
		result = append(result, neighbor)
	}
	return result
}

// Edges returns all unique edges.
func (g *Graph) Edges() []Edge {
	var result []Edge
	seen := make(map[[2]string]bool)
	for src, neighbors := range g.adj {
		for tgt, edges := range neighbors {
			key := edgeKey(src, tgt)
			if !seen[key] {
				result = append(result, edges...)
				seen[key] = true
			}
		}
	}
	return result
}

// EdgesBetween returns edges between two specific nodes.
func (g *Graph) EdgesBetween(a, b string) []Edge {
	return g.adj[a][b]
}

// SetHyperedges sets the graph's hyperedges.
func (g *Graph) SetHyperedges(h []Hyperedge) {
	g.hyperedges = h
}

// Hyperedges returns the graph's hyperedges.
func (g *Graph) Hyperedges() []Hyperedge { return g.hyperedges }

// SetCommunity sets the community assignment for a node.
func (g *Graph) SetCommunity(nodeID string, community int) {
	if n, ok := g.nodes[nodeID]; ok {
		n.Community = community
		g.nodes[nodeID] = n
	}
}

// Adj returns the adjacency map for a node.
func (g *Graph) Adj() map[string]map[string][]Edge { return g.adj }

// BuildFromExtraction creates a Graph from an Extraction.
func BuildFromExtraction(ext *Extraction) *Graph {
	g := NewGraph()

	for _, n := range ext.Nodes {
		g.AddNode(n)
	}
	for _, e := range ext.Edges {
		g.AddEdge(e)
	}
	if len(ext.Hyperedges) > 0 {
		g.SetHyperedges(ext.Hyperedges)
	}

	return g
}

// MergeExtractions combines multiple extractions into one.
func MergeExtractions(extractions []*Extraction) *Extraction {
	merged := &Extraction{}
	for _, ext := range extractions {
		merged.Nodes = append(merged.Nodes, ext.Nodes...)
		merged.Edges = append(merged.Edges, ext.Edges...)
		merged.Hyperedges = append(merged.Hyperedges, ext.Hyperedges...)
		merged.InputTokens += ext.InputTokens
		merged.OutputTokens += ext.OutputTokens
	}
	return merged
}

// ToGraphData converts the in-memory Graph to the JSON-serializable GraphData.
func (g *Graph) ToGraphData() *GraphData {
	data := &GraphData{
		Directed:   false,
		Multigraph: false,
	}

	for _, n := range g.nodes {
		data.Nodes = append(data.Nodes, n)
	}
	data.Links = g.Edges()
	data.Hyperedges = g.hyperedges

	return data
}

// helpers

func edgeKey(a, b string) [2]string {
	if a < b {
		return [2]string{a, b}
	}
	return [2]string{b, a}
}

func trimChars(s, chars string) string {
	for len(s) > 0 && containsChar(chars, s[0]) {
		s = s[1:]
	}
	for len(s) > 0 && containsChar(chars, s[len(s)-1]) {
		s = s[:len(s)-1]
	}
	return s
}

func containsChar(chars string, c byte) bool {
	for i := 0; i < len(chars); i++ {
		if chars[i] == c {
			return true
		}
	}
	return false
}

func join(parts []string, sep string) string {
	if len(parts) == 0 {
		return ""
	}
	result := parts[0]
	for _, p := range parts[1:] {
		result += sep + p
	}
	return result
}

func toLower(s string) string {
	b := make([]byte, len(s))
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c >= 'A' && c <= 'Z' {
			c += 32
		}
		b[i] = c
	}
	return string(b)
}
